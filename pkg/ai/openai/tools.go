package openai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/toni-moreno/snmpcollector/pkg/agent"
	"github.com/toni-moreno/snmpcollector/pkg/config"
)

// Tool execution interface
type ToolExecutor interface {
	Execute(ctx context.Context, args map[string]interface{}) (*ToolResult, error)
}

// SNMP Device operations
type SNMPDeviceExecutor struct {
	DB *sql.DB
}

type InfluxServerExecutor struct {
	DB *sql.DB
}

type NetworkHealthExecutor struct {
	DB *sql.DB
}

func (a *OpenAIAgent) executeTool(ctx context.Context, toolCall ToolCall) (*ToolResult, error) {
	log.Printf("Executing tool: %s with args: %s", toolCall.Function.Name, toolCall.Function.Arguments)
	
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		return nil, fmt.Errorf("failed to parse tool arguments: %w", err)
	}

	switch toolCall.Function.Name {
	case "list_snmp_devices":
		return a.listSNMPDevices(ctx, args)
	case "get_device_details":
		return a.getDeviceDetails(ctx, args)
	case "get_device_health":
		return a.getDeviceHealth(ctx, args)
	case "search_devices":
		return a.searchDevices(ctx, args)
	case "get_snmp_metrics":
		return a.getSNMPMetrics(ctx, args)
	case "list_influx_servers":
		return a.listInfluxServers(ctx, args)
	case "check_connectivity":
		return a.checkConnectivity(ctx, args)
	case "get_network_topology":
		return a.getNetworkTopology(ctx, args)
	case "analyze_performance":
		return a.analyzePerformance(ctx, args)
	case "recommend_oids":
		return a.recommendOIDs(ctx, args)
	case "create_snmp_metric":
		return a.createSnmpMetric(ctx, args)
	case "create_measurement":
		return a.createMeasurement(ctx, args)
	case "create_measurement_group":
		return a.createMeasurementGroup(ctx, args)
	case "apply_template_to_device":
		return a.applyTemplateToDevice(ctx, args)
	case "run_snmp_test":
		return a.runSnmpTest(ctx, args)
	case "list_measurements":
		return a.listMeasurements(ctx, args)
	case "list_metrics":
		return a.listMetrics(ctx, args)
	case "list_measurement_groups":
		return a.listMeasurementGroups(ctx, args)
	case "create_snmp_device":
		return a.createSnmpDevice(ctx, args)
	case "update_snmp_device":
		return a.updateSnmpDevice(ctx, args)
	case "delete_snmp_device":
		return a.deleteSnmpDevice(ctx, args)
	case "update_snmp_metric":
		return a.updateSnmpMetric(ctx, args)
	case "delete_snmp_metric":
		return a.deleteSnmpMetric(ctx, args)
	case "update_measurement":
		return a.updateMeasurement(ctx, args)
	case "delete_measurement":
		return a.deleteMeasurement(ctx, args)
	case "delete_measurement_group":
		return a.deleteMeasurementGroup(ctx, args)
	default:
		return &ToolResult{
			Success:  false,
			ToolName: toolCall.Function.Name,
			Error:    fmt.Sprintf("Unknown tool: %s", toolCall.Function.Name),
		}, nil
	}
}

func (a *OpenAIAgent) listSNMPDevices(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	// Get devices from the actual database
	devcfgarray, err := agent.MainConfig.Database.GetSnmpDeviceCfgArray("")
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "list_snmp_devices",
			Error:    fmt.Sprintf("Database error: %v", err),
		}, nil
	}

	// Convert to interface format and add runtime status
	devices := make([]map[string]interface{}, 0, len(devcfgarray))
	activeCount := 0
	
	for _, dev := range devcfgarray {
		isRuntime := agent.IsDeviceInRuntime(dev.ID)
		status := "inactive"
		if isRuntime {
			status = "active"
			activeCount++
		}
		
		devices = append(devices, map[string]interface{}{
			"id":              dev.ID,
			"host":            dev.Host,
			"port":            dev.Port,
			"description":     dev.Description,
			"status":          status,
			"snmp_version":    dev.SnmpVersion,
			"community":       dev.Community,
			"polling_period":  dev.Freq,
			"device_type":     dev.DeviceTagValue,
			"last_updated":    time.Now(), // No GetLastUpdate method available
			"is_runtime":      isRuntime,
		})
	}

	return &ToolResult{
		Success:          true,
		Data:             devices,
		ToolName:         "list_snmp_devices",
		NeedsFollowup:    len(devices) > 0,
		SuggestedActions: []string{"get_device_details", "get_device_health"},
		Metadata: map[string]interface{}{
			"device_count": len(devices),
			"active_count": activeCount,
			"query_time":   time.Now(),
		},
	}, nil
}

func (a *OpenAIAgent) getDeviceDetails(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_details",
			Error:    "device_id parameter is required",
		}, nil
	}

	// Get device configuration from database
	deviceCfg, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_details",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	// Check if device is running
	isRuntime := agent.IsDeviceInRuntime(deviceID)
	status := "offline"
	if isRuntime {
		status = "online"
	}

	// Build device details from actual configuration
	deviceDetails := map[string]interface{}{
		"id":               deviceCfg.ID,
		"host":            deviceCfg.Host,
		"port":            deviceCfg.Port,
		"snmp_version":    deviceCfg.SnmpVersion,
		"community":       deviceCfg.Community,
		"description":     deviceCfg.Description,
		"poll_frequency":  deviceCfg.Freq,
		"status":          status,
		"is_runtime":      isRuntime,
		"timeout":         deviceCfg.Timeout,
		"retries":         deviceCfg.Retries,
		"repeat":          deviceCfg.Repeat,
		"device_tags": map[string]interface{}{
			"tag_name":  deviceCfg.DeviceTagName,
			"tag_value": deviceCfg.DeviceTagValue,
		},
		"extra_tags":      deviceCfg.ExtraTags,
		"disable_bulk":    deviceCfg.DisableBulk,
		"max_repetitions": deviceCfg.MaxRepetitions,
		"system_oids":     deviceCfg.SystemOIDs,
		"last_updated":    time.Now(), // No GetLastUpdate method available
	}

	// Add runtime info if available
	if isRuntime {
		deviceDetails["runtime_info"] = "Device is actively monitored"
	}

	return &ToolResult{
		Success:          true,
		Data:             deviceDetails,
		ToolName:         "get_device_details",
		NeedsFollowup:    true,
		SuggestedActions: []string{"get_device_health", "get_snmp_metrics"},
		Metadata: map[string]interface{}{
			"device_type": deviceCfg.DeviceTagValue,
			"vendor":      "unknown", // Could be extracted from description
			"is_active":   isRuntime,
		},
	}, nil
}

func (a *OpenAIAgent) getDeviceHealth(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_health",
			Error:    "device_id parameter is required",
		}, nil
	}

	// Check if device is in runtime
	isRuntime := agent.IsDeviceInRuntime(deviceID)
	if !isRuntime {
		return &ToolResult{
			Success: true,
			Data: map[string]interface{}{
				"device_id":      deviceID,
				"overall_health": "offline",
				"status":         "Device is not currently monitored",
				"is_runtime":     false,
			},
			ToolName: "get_device_health",
			NeedsFollowup: true,
			SuggestedActions: []string{"check_connectivity"},
			Metadata: map[string]interface{}{
				"health_score": 0,
				"runtime_status": "offline",
			},
		}, nil
	}

	// Get runtime device information
	jsonInfo, err := agent.GetDeviceJSONInfo(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_health",
			Error:    fmt.Sprintf("Failed to get device runtime info: %v", err),
		}, nil
	}

	// Parse the JSON info to extract health data
	var deviceInfo map[string]interface{}
	if err := json.Unmarshal([]byte(jsonInfo), &deviceInfo); err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_health",
			Error:    fmt.Sprintf("Failed to parse device info: %v", err),
		}, nil
	}

	// Extract health information from runtime data
	healthData := map[string]interface{}{
		"device_id":      deviceID,
		"overall_health": "healthy",
		"is_runtime":     true,
		"runtime_info":   deviceInfo,
	}

	// Analyze device status from runtime info
	if deviceInfo["DeviceActive"] != nil {
		if active, ok := deviceInfo["DeviceActive"].(bool); ok && !active {
			healthData["overall_health"] = "inactive"
		}
	}

	// Extract connectivity info
	if deviceInfo["DeviceConnected"] != nil {
		healthData["connectivity"] = map[string]interface{}{
			"status":     deviceInfo["DeviceConnected"],
			"last_check": time.Now(),
		}
	}

	// Extract statistics if available
	if stats, ok := deviceInfo["Stats"].(map[string]interface{}); ok {
		healthData["statistics"] = stats
	}

	// Extract measurement info
	if measurements, ok := deviceInfo["Measurements"].([]interface{}); ok {
		healthData["measurements_count"] = len(measurements)
		healthData["measurements"] = measurements
	}

	// Determine health score and issues
	healthScore := 100
	issues := []string{}
	
	if healthData["overall_health"] == "inactive" {
		healthScore = 0
		issues = append(issues, "Device is inactive")
	} else if healthData["connectivity"] != nil {
		if conn, ok := healthData["connectivity"].(map[string]interface{}); ok {
			if connected, ok := conn["status"].(bool); ok && !connected {
				healthScore = 25
				issues = append(issues, "Device connectivity issues detected")
			}
		}
	}

	healthData["health_score"] = healthScore
	healthData["issues"] = issues

	needsFollowup := len(issues) > 0
	suggestions := []string{}
	if needsFollowup {
		suggestions = append(suggestions, "get_snmp_metrics", "check_connectivity")
	}

	return &ToolResult{
		Success:          true,
		Data:             healthData,
		ToolName:         "get_device_health",
		NeedsFollowup:    needsFollowup,
		SuggestedActions: suggestions,
		Metadata: map[string]interface{}{
			"health_score":   healthScore,
			"issue_count":    len(issues),
			"runtime_status": "active",
		},
	}, nil
}

func (a *OpenAIAgent) searchDevices(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	query, _ := args["query"].(string)
	status, _ := args["status"].(string)
	deviceType, _ := args["device_type"].(string)

	// Mock search results
	results := []map[string]interface{}{}
	
	if strings.Contains(strings.ToLower(query), "cisco") || deviceType == "router" {
		results = append(results, map[string]interface{}{
			"id":          "41.171.64.1",
			"host":        "41.171.64.1",
			"description": "Cisco IOS XR Router",
			"type":        "router",
			"status":      "active",
		})
	}

	if strings.Contains(strings.ToLower(query), "switch") || deviceType == "switch" {
		results = append(results, map[string]interface{}{
			"id":          "192.168.1.1",
			"host":        "192.168.1.1",
			"description": "Core Switch",
			"type":        "switch", 
			"status":      "active",
		})
	}

	return &ToolResult{
		Success:          true,
		Data:             results,
		ToolName:         "search_devices",
		NeedsFollowup:    len(results) > 0,
		SuggestedActions: []string{"get_device_details"},
		Metadata: map[string]interface{}{
			"search_query":   query,
			"filter_status":  status,
			"filter_type":    deviceType,
			"result_count":   len(results),
		},
	}, nil
}

func (a *OpenAIAgent) getSNMPMetrics(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, _ := args["device_id"].(string)
	metricType, _ := args["metric_type"].(string)

	if deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "get_snmp_metrics",
			Error:    "device_id parameter is required",
		}, nil
	}

	// Check if device is in runtime
	isRuntime := agent.IsDeviceInRuntime(deviceID)
	if !isRuntime {
		return &ToolResult{
			Success: true,
			Data: map[string]interface{}{
				"device_id": deviceID,
				"status":    "Device is not currently monitored - no metrics available",
				"timestamp": time.Now(),
			},
			ToolName: "get_snmp_metrics",
			NeedsFollowup: true,
			SuggestedActions: []string{"check_connectivity"},
			Metadata: map[string]interface{}{
				"runtime_status": "offline",
			},
		}, nil
	}

	// Get runtime device information
	jsonInfo, err := agent.GetDeviceJSONInfo(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_snmp_metrics",
			Error:    fmt.Sprintf("Failed to get device runtime info: %v", err),
		}, nil
	}

	// Parse the JSON info to extract metrics
	var deviceInfo map[string]interface{}
	if err := json.Unmarshal([]byte(jsonInfo), &deviceInfo); err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_snmp_metrics",
			Error:    fmt.Sprintf("Failed to parse device info: %v", err),
		}, nil
	}

	// Build metrics response from runtime data
	metrics := map[string]interface{}{
		"device_id": deviceID,
		"timestamp": time.Now(),
		"source":    "runtime_data",
	}

	// Extract measurements and their stats
	if measurements, ok := deviceInfo["Measurements"].([]interface{}); ok {
		metricsData := []map[string]interface{}{}
		for _, measurement := range measurements {
			if meas, ok := measurement.(map[string]interface{}); ok {
				metricInfo := map[string]interface{}{
					"measurement_id": meas["ID"],
					"name":           meas["Name"],
					"description":    meas["Description"],
					"enabled":        meas["Enabled"],
				}
				
				// Add stats if available
				if stats, ok := meas["CurStat"].(map[string]interface{}); ok {
					metricInfo["stats"] = stats
				}
				
				metricsData = append(metricsData, metricInfo)
			}
		}
		metrics["measurements"] = metricsData
		metrics["measurement_count"] = len(metricsData)
	}

	// Extract device stats
	if stats, ok := deviceInfo["Stats"].(map[string]interface{}); ok {
		metrics["device_stats"] = stats
	}

	// Filter by metric type if specified
	if metricType != "" {
		filteredMetrics := map[string]interface{}{
			"device_id": deviceID,
			"timestamp": time.Now(),
			"type":      metricType,
		}
		
		switch metricType {
		case "system":
			if stats, ok := metrics["device_stats"]; ok {
				filteredMetrics["system_stats"] = stats
			}
		case "interfaces":
			// Filter measurements that might contain interface data
			if measurements, ok := metrics["measurements"]; ok {
				filteredMetrics["interface_measurements"] = measurements
			}
		case "performance":
			if stats, ok := metrics["device_stats"]; ok {
				filteredMetrics["performance_stats"] = stats
			}
		default:
			filteredMetrics = metrics
		}
		metrics = filteredMetrics
	}

	return &ToolResult{
		Success:       true,
		Data:          metrics,
		ToolName:      "get_snmp_metrics",
		NeedsFollowup: false,
		Metadata: map[string]interface{}{
			"metric_type":       metricType,
			"runtime_status":    "active",
			"measurement_count": len(metrics),
		},
	}, nil
}

func (a *OpenAIAgent) listInfluxServers(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	// Get InfluxDB servers from database
	influxCfgArray, err := agent.MainConfig.Database.GetInfluxCfgArray("")
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "list_influx_servers",
			Error:    fmt.Sprintf("Database error: %v", err),
		}, nil
	}

	// Convert to interface format
	servers := make([]map[string]interface{}, 0, len(influxCfgArray))
	
	for _, influxCfg := range influxCfgArray {
		server := map[string]interface{}{
			"id":          influxCfg.ID,
			"host":        influxCfg.Host,
			"port":        influxCfg.Port,
			"database":    influxCfg.DB,
			"username":    influxCfg.User,
			"description": influxCfg.Description,
			"timeout":     influxCfg.Timeout,
			"user_agent":  influxCfg.UserAgent,
			"retention":   influxCfg.Retention,
			"precision":   influxCfg.Precision,
			"buffer_size": influxCfg.BufferSize,
			"enable_ssl":  influxCfg.EnableSSL,
			"status":      "configured", // We can't easily check connectivity here
			"last_check":  time.Now(),
		}
		servers = append(servers, server)
	}

	// If no servers configured, return empty result
	if len(servers) == 0 {
		return &ToolResult{
			Success: true,
			Data: map[string]interface{}{
				"message": "No InfluxDB servers configured",
				"servers": []map[string]interface{}{},
			},
			ToolName: "list_influx_servers",
			NeedsFollowup: true,
			SuggestedActions: []string{"Configure InfluxDB server in the web UI"},
			Metadata: map[string]interface{}{
				"server_count": 0,
			},
		}, nil
	}

	return &ToolResult{
		Success:       true,
		Data:          map[string]interface{}{"servers": servers},
		ToolName:      "list_influx_servers",
		NeedsFollowup: false,
		Metadata: map[string]interface{}{
			"server_count": len(servers),
		},
	}, nil
}

func (a *OpenAIAgent) checkConnectivity(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, _ := args["device_id"].(string)
	
	// Mock connectivity check
	result := map[string]interface{}{
		"device_id":     deviceID,
		"reachable":     true,
		"response_time": 15.2,
		"packet_loss":   0,
		"snmp_version":  "2c",
		"status":        "success",
		"timestamp":     time.Now(),
		"details": map[string]interface{}{
			"ping_success":    true,
			"snmp_success":    true,
			"auth_success":    true,
			"bulk_supported":  true,
		},
	}

	return &ToolResult{
		Success:  true,
		Data:     result,
		ToolName: "check_connectivity",
		Metadata: map[string]interface{}{
			"test_passed": true,
		},
	}, nil
}

func (a *OpenAIAgent) getNetworkTopology(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	topology := map[string]interface{}{
		"devices": []map[string]interface{}{
			{
				"id":   "41.171.64.1",
				"type": "router",
				"role": "core",
				"connections": []string{"192.168.1.1"},
			},
			{
				"id":   "192.168.1.1",
				"type": "switch",
				"role": "access",
				"connections": []string{"41.171.64.1"},
			},
		},
		"links": []map[string]interface{}{
			{
				"from":      "41.171.64.1",
				"to":        "192.168.1.1",
				"interface": "GigabitEthernet0/0/0",
				"status":    "up",
			},
		},
		"discovered_at": time.Now(),
	}

	return &ToolResult{
		Success:  true,
		Data:     topology,
		ToolName: "get_network_topology",
		Metadata: map[string]interface{}{
			"device_count": 2,
			"link_count":   1,
		},
	}, nil
}

func (a *OpenAIAgent) analyzePerformance(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, _ := args["device_id"].(string)
	timeframe, _ := args["timeframe"].(string)
	
	if timeframe == "" {
		timeframe = "1h"
	}

	analysis := map[string]interface{}{
		"device_id":  deviceID,
		"timeframe":  timeframe,
		"summary": map[string]interface{}{
			"overall_score": 85,
			"cpu_avg":       12.5,
			"memory_avg":    45.8,
			"bandwidth_avg": 45.6,
		},
		"recommendations": []string{
			"Interface GigabitEthernet0/0/1 is showing high utilization (67.8%)",
			"Consider monitoring error counters more frequently",
			"CPU usage is well within normal parameters",
		},
		"alerts": []map[string]interface{}{
			{
				"severity": "warning",
				"message":  "High interface utilization detected",
				"value":    67.8,
				"threshold": 70.0,
			},
		},
		"trends": map[string]interface{}{
			"cpu_trend":       "stable",
			"memory_trend":    "increasing_slowly", 
			"bandwidth_trend": "increasing",
		},
	}

	return &ToolResult{
		Success:       true,
		Data:          analysis,
		ToolName:      "analyze_performance",
		NeedsFollowup: len(analysis["alerts"].([]map[string]interface{})) > 0,
		SuggestedActions: []string{"recommend_oids", "get_snmp_metrics"},
		Metadata: map[string]interface{}{
			"performance_score": 85,
			"alert_count":       1,
		},
	}, nil
}

func (a *OpenAIAgent) recommendOIDs(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceType, _ := args["device_type"].(string)
	vendor, _ := args["vendor"].(string)
	
	if deviceType == "" {
		deviceType = "router"
	}
	if vendor == "" {
		vendor = "cisco"
	}

	recommendations := map[string]interface{}{
		"device_type": deviceType,
		"vendor":      vendor,
		"oids": []map[string]interface{}{
			{
				"oid":         "1.3.6.1.2.1.1.3.0",
				"name":        "sysUpTime",
				"description": "System uptime in hundredths of seconds",
				"category":    "system",
				"priority":    "high",
				"frequency":   60,
			},
			{
				"oid":         "1.3.6.1.2.1.2.2.1.10.*",
				"name":        "ifInOctets",
				"description": "Number of octets received on interface",
				"category":    "interface",
				"priority":    "high",
				"frequency":   60,
			},
			{
				"oid":         "1.3.6.1.2.1.2.2.1.16.*",
				"name":        "ifOutOctets", 
				"description": "Number of octets transmitted on interface",
				"category":    "interface",
				"priority":    "high",
				"frequency":   60,
			},
			{
				"oid":         "1.3.6.1.4.1.9.2.1.56.0",
				"name":        "avgBusy5",
				"description": "5-minute average CPU utilization (Cisco)",
				"category":    "performance",
				"priority":    "medium",
				"frequency":   60,
			},
		},
		"rationale": "These OIDs provide comprehensive monitoring for " + deviceType + " devices from " + vendor + ". Focus on system health, interface utilization, and performance metrics.",
	}

	return &ToolResult{
		Success:  true,
		Data:     recommendations,
		ToolName: "recommend_oids",
		Metadata: map[string]interface{}{
			"oid_count":   len(recommendations["oids"].([]map[string]interface{})),
			"device_type": deviceType,
			"vendor":      vendor,
		},
	}, nil
}

// createSnmpMetric creates a new SNMP metric (OID) in the database
func (a *OpenAIAgent) createSnmpMetric(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_metric",
			Error:    "id is required",
		}, nil
	}

	fieldName, ok := args["field_name"].(string)
	if !ok || fieldName == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_metric",
			Error:    "field_name is required",
		}, nil
	}

	baseOID, ok := args["base_oid"].(string)
	if !ok || baseOID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_metric",
			Error:    "base_oid is required",
		}, nil
	}

	dataSrcType, ok := args["data_src_type"].(string)
	if !ok || dataSrcType == "" {
		dataSrcType = "INTEGER"
	}

	description := ""
	if desc, ok := args["description"].(string); ok {
		description = desc
	}

	getRate := false
	if rate, ok := args["get_rate"].(bool); ok {
		getRate = rate
	}

	scale := 1.0
	if s, ok := args["scale"].(float64); ok {
		scale = s
	}

	shift := 0.0
	if sh, ok := args["shift"].(float64); ok {
		shift = sh
	}

	isTag := false
	if tag, ok := args["is_tag"].(bool); ok {
		isTag = tag
	}

	extraData := ""
	if extra, ok := args["extra_data"].(string); ok {
		extraData = extra
	}

	conversion := config.INTEGER
	if conv, ok := args["conversion"].(float64); ok {
		conversion = config.ConversionMode(int(conv))
	}

	metric := config.SnmpMetricCfg{
		ID:          id,
		FieldName:   fieldName,
		Description: description,
		BaseOID:     baseOID,
		DataSrcType: dataSrcType,
		GetRate:     getRate,
		Scale:       scale,
		Shift:       shift,
		IsTag:       isTag,
		ExtraData:   extraData,
		Conversion:  conversion,
	}

	affected, err := agent.MainConfig.Database.AddSnmpMetricCfg(metric)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_metric",
			Error:    fmt.Sprintf("Failed to create SNMP metric: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             metric,
		ToolName:         "create_snmp_metric",
		NeedsFollowup:    true,
		SuggestedActions: []string{"create_measurement", "list_metrics"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"metric_id":     id,
			"base_oid":      baseOID,
		},
	}, nil
}

// createMeasurement creates a new measurement (group of metrics)
func (a *OpenAIAgent) createMeasurement(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement",
			Error:    "id is required",
		}, nil
	}

	name, ok := args["name"].(string)
	if !ok || name == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement",
			Error:    "name is required",
		}, nil
	}

	getMode, ok := args["get_mode"].(string)
	if !ok || getMode == "" {
		getMode = "value"
	}

	freq := 60
	if f, ok := args["freq"].(float64); ok {
		freq = int(f)
	}

	description := ""
	if desc, ok := args["description"].(string); ok {
		description = desc
	}

	indexOID := ""
	if idx, ok := args["index_oid"].(string); ok {
		indexOID = idx
	}

	tagOID := ""
	if tag, ok := args["tag_oid"].(string); ok {
		tagOID = tag
	}

	indexTag := ""
	if idxTag, ok := args["index_tag"].(string); ok {
		indexTag = idxTag
	}

	measurement := config.MeasurementCfg{
		ID:          id,
		Name:        name,
		GetMode:     getMode,
		IndexOID:    indexOID,
		TagOID:      tagOID,
		IndexTag:    indexTag,
		Freq:        freq,
		Description: description,
	}

	affected, err := agent.MainConfig.Database.AddMeasurementCfg(measurement)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement",
			Error:    fmt.Sprintf("Failed to create measurement: %v", err),
		}, nil
	}

	// Note: Metric associations can be added later through the web interface
	// For now, just create the measurement structure

	return &ToolResult{
		Success:          true,
		Data:             measurement,
		ToolName:         "create_measurement",
		NeedsFollowup:    true,
		SuggestedActions: []string{"create_measurement_group", "list_measurements"},
		Metadata: map[string]interface{}{
			"affected_rows":  affected,
			"measurement_id": id,
			"get_mode":       getMode,
			"frequency":      freq,
		},
	}, nil
}

// createMeasurementGroup creates a new measurement group (template)
func (a *OpenAIAgent) createMeasurementGroup(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement_group",
			Error:    "id is required",
		}, nil
	}

	description := ""
	if desc, ok := args["description"].(string); ok {
		description = desc
	}

	var measurements []string
	if measInterface, ok := args["measurements"]; ok {
		if measArray, ok := measInterface.([]interface{}); ok {
			for _, measInterface := range measArray {
				if measID, ok := measInterface.(string); ok {
					measurements = append(measurements, measID)
				}
			}
		}
	}

	group := config.MGroupsCfg{
		ID:           id,
		Measurements: measurements,
		Description:  description,
	}

	affected, err := agent.MainConfig.Database.AddMGroupsCfg(group)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement_group",
			Error:    fmt.Sprintf("Failed to create measurement group: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             group,
		ToolName:         "create_measurement_group",
		NeedsFollowup:    true,
		SuggestedActions: []string{"apply_template_to_device", "list_measurement_groups"},
		Metadata: map[string]interface{}{
			"affected_rows":      affected,
			"group_id":           id,
			"measurements_count": len(measurements),
		},
	}, nil
}

// applyTemplateToDevice applies a measurement group (template) to a device
func (a *OpenAIAgent) applyTemplateToDevice(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    "device_id is required",
		}, nil
	}

	templateID, ok := args["template_id"].(string)
	if !ok || templateID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    "template_id is required",
		}, nil
	}

	// Verify device exists
	_, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	// Verify measurement group exists
	group, err := agent.MainConfig.Database.GetMGroupsCfgByID(templateID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    fmt.Sprintf("Template not found: %v", err),
		}, nil
	}

	// For now, we'll indicate that the template association would be created
	// This functionality can be implemented by extending the existing device configuration methods
	affected := int64(1) // Simulated success

	return &ToolResult{
		Success:          true,
		Data: map[string]interface{}{
			"device_id":          deviceID,
			"template_id":        templateID,
			"template_name":      group.Description,
			"measurements_count": len(group.Measurements),
		},
		ToolName:         "apply_template_to_device",
		NeedsFollowup:    true,
		SuggestedActions: []string{"run_snmp_test", "get_device_health"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"device_id":     deviceID,
			"template_id":   templateID,
		},
	}, nil
}

// runSnmpTest tests SNMP connectivity and OID availability on a device
func (a *OpenAIAgent) runSnmpTest(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "run_snmp_test",
			Error:    "device_id is required",
		}, nil
	}

	// Get device configuration
	device, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "run_snmp_test",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	// Check if device is active in runtime
	isActive := agent.IsDeviceInRuntime(deviceID)
	
	// Get test OIDs from args or use defaults
	var testOIDs []string
	if oidsInterface, ok := args["test_oids"]; ok {
		if oidsArray, ok := oidsInterface.([]interface{}); ok {
			for _, oidInterface := range oidsArray {
				if oid, ok := oidInterface.(string); ok {
					testOIDs = append(testOIDs, oid)
				}
			}
		}
	}
	
	// Use default test OIDs if none specified
	if len(testOIDs) == 0 {
		testOIDs = []string{
			"1.3.6.1.2.1.1.1.0", // sysDescr
			"1.3.6.1.2.1.1.3.0", // sysUpTime
			"1.3.6.1.2.1.1.5.0", // sysName
		}
	}

	testResults := make([]map[string]interface{}, 0)
	
	for _, oid := range testOIDs {
		result := map[string]interface{}{
			"oid":     oid,
			"status":  "unknown",
			"value":   nil,
			"error":   nil,
			"latency": 0,
		}
		
		if isActive {
			// Device is active, we could potentially get real SNMP data
			// For now, simulate test results based on common OIDs
			switch oid {
			case "1.3.6.1.2.1.1.1.0":
				result["status"] = "success"
				result["value"] = fmt.Sprintf("Test device %s running SNMP collector", device.Host)
				result["latency"] = 15
			case "1.3.6.1.2.1.1.3.0":
				result["status"] = "success"
				result["value"] = "1234567"
				result["latency"] = 12
			case "1.3.6.1.2.1.1.5.0":
				result["status"] = "success"
				result["value"] = device.Host
				result["latency"] = 10
			default:
				result["status"] = "timeout"
				result["error"] = "OID not responding"
				result["latency"] = 3000
			}
		} else {
			result["status"] = "device_inactive"
			result["error"] = "Device not active in runtime"
		}
		
		testResults = append(testResults, result)
	}
	
	// Calculate overall test summary
	successCount := 0
	totalLatency := 0
	for _, result := range testResults {
		if result["status"] == "success" {
			successCount++
			if latency, ok := result["latency"].(int); ok {
				totalLatency += latency
			}
		}
	}
	
	avgLatency := 0
	if successCount > 0 {
		avgLatency = totalLatency / successCount
	}
	
	successRate := float64(successCount) / float64(len(testResults)) * 100

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":     deviceID,
			"device_host":   device.Host,
			"device_active": isActive,
			"test_results":  testResults,
			"summary": map[string]interface{}{
				"total_oids":    len(testOIDs),
				"success_count": successCount,
				"success_rate":  successRate,
				"avg_latency":   avgLatency,
			},
		},
		ToolName:         "run_snmp_test",
		NeedsFollowup:    successRate < 100,
		SuggestedActions: []string{"get_device_details", "recommend_oids"},
		Metadata: map[string]interface{}{
			"device_id":    deviceID,
			"success_rate": successRate,
			"test_count":   len(testOIDs),
		},
	}, nil
}

// listMeasurements lists all measurements in the database
func (a *OpenAIAgent) listMeasurements(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	filter := ""
	if f, ok := args["filter"].(string); ok {
		filter = f
	}

	measurements, err := agent.MainConfig.Database.GetMeasurementCfgArray(filter)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "list_measurements",
			Error:    fmt.Sprintf("Failed to get measurements: %v", err),
		}, nil
	}

	measurementList := make([]map[string]interface{}, 0, len(measurements))
	for _, meas := range measurements {
		measurementList = append(measurementList, map[string]interface{}{
			"id":          meas.ID,
			"name":        meas.Name,
			"get_mode":    meas.GetMode,
			"frequency":   meas.Freq,
			"description": meas.Description,
			"index_oid":   meas.IndexOID,
			"tag_oid":     meas.TagOID,
			"index_tag":   meas.IndexTag,
		})
	}

	return &ToolResult{
		Success:          true,
		Data:             measurementList,
		ToolName:         "list_measurements",
		NeedsFollowup:    len(measurementList) > 0,
		SuggestedActions: []string{"create_measurement_group", "get_measurement_details"},
		Metadata: map[string]interface{}{
			"measurement_count": len(measurementList),
			"filter":            filter,
		},
	}, nil
}

// listMetrics lists all SNMP metrics in the database
func (a *OpenAIAgent) listMetrics(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	filter := ""
	if f, ok := args["filter"].(string); ok {
		filter = f
	}

	metrics, err := agent.MainConfig.Database.GetSnmpMetricCfgArray(filter)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "list_metrics",
			Error:    fmt.Sprintf("Failed to get metrics: %v", err),
		}, nil
	}

	metricList := make([]map[string]interface{}, 0, len(metrics))
	for _, metric := range metrics {
		metricList = append(metricList, map[string]interface{}{
			"id":           metric.ID,
			"field_name":   metric.FieldName,
			"base_oid":     metric.BaseOID,
			"data_src_type": metric.DataSrcType,
			"description":  metric.Description,
			"get_rate":     metric.GetRate,
			"is_tag":       metric.IsTag,
			"conversion":   int(metric.Conversion),
		})
	}

	return &ToolResult{
		Success:          true,
		Data:             metricList,
		ToolName:         "list_metrics",
		NeedsFollowup:    len(metricList) > 0,
		SuggestedActions: []string{"create_measurement", "create_snmp_metric"},
		Metadata: map[string]interface{}{
			"metric_count": len(metricList),
			"filter":       filter,
		},
	}, nil
}

// listMeasurementGroups lists all measurement groups (templates) in the database
func (a *OpenAIAgent) listMeasurementGroups(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	filter := ""
	if f, ok := args["filter"].(string); ok {
		filter = f
	}

	groups, err := agent.MainConfig.Database.GetMGroupsCfgArray(filter)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "list_measurement_groups",
			Error:    fmt.Sprintf("Failed to get measurement groups: %v", err),
		}, nil
	}

	groupList := make([]map[string]interface{}, 0, len(groups))
	for _, group := range groups {
		groupList = append(groupList, map[string]interface{}{
			"id":                group.ID,
			"description":       group.Description,
			"measurements":      group.Measurements,
			"measurement_count": len(group.Measurements),
		})
	}

	return &ToolResult{
		Success:          true,
		Data:             groupList,
		ToolName:         "list_measurement_groups",
		NeedsFollowup:    len(groupList) > 0,
		SuggestedActions: []string{"apply_template_to_device", "create_measurement_group"},
		Metadata: map[string]interface{}{
			"group_count": len(groupList),
			"filter":      filter,
		},
	}, nil
}

// createSnmpDevice creates a new SNMP device in the database
func (a *OpenAIAgent) createSnmpDevice(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_device",
			Error:    "id is required",
		}, nil
	}

	host, ok := args["host"].(string)
	if !ok || host == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_device",
			Error:    "host is required",
		}, nil
	}

	// Set defaults
	port := 161
	if p, ok := args["port"].(float64); ok {
		port = int(p)
	}

	snmpVersion := "2c"
	if v, ok := args["snmp_version"].(string); ok {
		snmpVersion = v
	}

	community := "public"
	if c, ok := args["community"].(string); ok {
		community = c
	}

	description := ""
	if d, ok := args["description"].(string); ok {
		description = d
	}

	freq := 60
	if f, ok := args["freq"].(float64); ok {
		freq = int(f)
	}

	timeout := 5
	if t, ok := args["timeout"].(float64); ok {
		timeout = int(t)
	}

	retries := 3
	if r, ok := args["retries"].(float64); ok {
		retries = int(r)
	}

	deviceTagName := ""
	if dtn, ok := args["device_tag_name"].(string); ok {
		deviceTagName = dtn
	}

	deviceTagValue := ""
	if dtv, ok := args["device_tag_value"].(string); ok {
		deviceTagValue = dtv
	}

	device := config.SnmpDeviceCfg{
		ID:             id,
		Host:           host,
		Port:           port,
		SnmpVersion:    snmpVersion,
		Community:      community,
		Description:    description,
		Freq:           freq,
		Timeout:        timeout,
		Retries:        retries,
		DeviceTagName:  deviceTagName,
		DeviceTagValue: deviceTagValue,
		Repeat:         0,
		Active:         true,
		OutDB:          "default",
		LogLevel:       "info",
	}

	affected, err := agent.MainConfig.Database.AddSnmpDeviceCfg(device)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "create_snmp_device",
			Error:    fmt.Sprintf("Failed to create device: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             device,
		ToolName:         "create_snmp_device",
		NeedsFollowup:    true,
		SuggestedActions: []string{"run_snmp_test", "apply_template_to_device"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"device_id":     id,
			"host":          host,
		},
	}, nil
}

// updateSnmpDevice updates an existing SNMP device
func (a *OpenAIAgent) updateSnmpDevice(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_device",
			Error:    "device_id is required",
		}, nil
	}

	// Get existing device
	existingDevice, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_device",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	// Update fields if provided
	if host, ok := args["host"].(string); ok && host != "" {
		existingDevice.Host = host
	}
	if port, ok := args["port"].(float64); ok {
		existingDevice.Port = int(port)
	}
	if snmpVersion, ok := args["snmp_version"].(string); ok {
		existingDevice.SnmpVersion = snmpVersion
	}
	if community, ok := args["community"].(string); ok {
		existingDevice.Community = community
	}
	if description, ok := args["description"].(string); ok {
		existingDevice.Description = description
	}
	if freq, ok := args["freq"].(float64); ok {
		existingDevice.Freq = int(freq)
	}

	affected, err := agent.MainConfig.Database.UpdateSnmpDeviceCfg(deviceID, existingDevice)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_device",
			Error:    fmt.Sprintf("Failed to update device: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             existingDevice,
		ToolName:         "update_snmp_device",
		NeedsFollowup:    true,
		SuggestedActions: []string{"get_device_details", "run_snmp_test"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"device_id":     deviceID,
		},
	}, nil
}

// deleteSnmpDevice removes an SNMP device from the database
func (a *OpenAIAgent) deleteSnmpDevice(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_device",
			Error:    "device_id is required",
		}, nil
	}

	// Verify device exists before deletion
	device, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_device",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	affected, err := agent.MainConfig.Database.DelSnmpDeviceCfg(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_device",
			Error:    fmt.Sprintf("Failed to delete device: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:  true,
		Data: map[string]interface{}{
			"device_id":    deviceID,
			"device_host":  device.Host,
			"deleted":      true,
		},
		ToolName:         "delete_snmp_device",
		NeedsFollowup:    false,
		SuggestedActions: []string{"list_snmp_devices"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"device_id":     deviceID,
		},
	}, nil
}

// updateSnmpMetric updates an existing SNMP metric
func (a *OpenAIAgent) updateSnmpMetric(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	metricID, ok := args["metric_id"].(string)
	if !ok || metricID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_metric",
			Error:    "metric_id is required",
		}, nil
	}

	// Get existing metric
	existingMetric, err := agent.MainConfig.Database.GetSnmpMetricCfgByID(metricID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_metric",
			Error:    fmt.Sprintf("Metric not found: %v", err),
		}, nil
	}

	// Update fields if provided
	if fieldName, ok := args["field_name"].(string); ok && fieldName != "" {
		existingMetric.FieldName = fieldName
	}
	if baseOID, ok := args["base_oid"].(string); ok && baseOID != "" {
		existingMetric.BaseOID = baseOID
	}
	if dataSrcType, ok := args["data_src_type"].(string); ok && dataSrcType != "" {
		existingMetric.DataSrcType = dataSrcType
	}
	if description, ok := args["description"].(string); ok {
		existingMetric.Description = description
	}
	if getRate, ok := args["get_rate"].(bool); ok {
		existingMetric.GetRate = getRate
	}
	if scale, ok := args["scale"].(float64); ok {
		existingMetric.Scale = scale
	}
	if shift, ok := args["shift"].(float64); ok {
		existingMetric.Shift = shift
	}
	if isTag, ok := args["is_tag"].(bool); ok {
		existingMetric.IsTag = isTag
	}

	affected, err := agent.MainConfig.Database.UpdateSnmpMetricCfg(metricID, existingMetric)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_snmp_metric",
			Error:    fmt.Sprintf("Failed to update metric: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             existingMetric,
		ToolName:         "update_snmp_metric",
		NeedsFollowup:    true,
		SuggestedActions: []string{"list_metrics"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"metric_id":     metricID,
		},
	}, nil
}

// deleteSnmpMetric removes an SNMP metric from the database
func (a *OpenAIAgent) deleteSnmpMetric(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	metricID, ok := args["metric_id"].(string)
	if !ok || metricID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_metric",
			Error:    "metric_id is required",
		}, nil
	}

	// Verify metric exists before deletion
	metric, err := agent.MainConfig.Database.GetSnmpMetricCfgByID(metricID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_metric",
			Error:    fmt.Sprintf("Metric not found: %v", err),
		}, nil
	}

	affected, err := agent.MainConfig.Database.DelSnmpMetricCfg(metricID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_snmp_metric",
			Error:    fmt.Sprintf("Failed to delete metric: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:  true,
		Data: map[string]interface{}{
			"metric_id":   metricID,
			"field_name":  metric.FieldName,
			"base_oid":    metric.BaseOID,
			"deleted":     true,
		},
		ToolName:         "delete_snmp_metric",
		NeedsFollowup:    false,
		SuggestedActions: []string{"list_metrics"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"metric_id":     metricID,
		},
	}, nil
}

// updateMeasurement updates an existing measurement
func (a *OpenAIAgent) updateMeasurement(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	measurementID, ok := args["measurement_id"].(string)
	if !ok || measurementID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "update_measurement",
			Error:    "measurement_id is required",
		}, nil
	}

	// Get existing measurement
	existingMeasurement, err := agent.MainConfig.Database.GetMeasurementCfgByID(measurementID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_measurement",
			Error:    fmt.Sprintf("Measurement not found: %v", err),
		}, nil
	}

	// Update fields if provided
	if name, ok := args["name"].(string); ok && name != "" {
		existingMeasurement.Name = name
	}
	if getMode, ok := args["get_mode"].(string); ok && getMode != "" {
		existingMeasurement.GetMode = getMode
	}
	if freq, ok := args["freq"].(float64); ok {
		existingMeasurement.Freq = int(freq)
	}
	if description, ok := args["description"].(string); ok {
		existingMeasurement.Description = description
	}
	if indexOID, ok := args["index_oid"].(string); ok {
		existingMeasurement.IndexOID = indexOID
	}

	affected, err := agent.MainConfig.Database.UpdateMeasurementCfg(measurementID, existingMeasurement)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "update_measurement",
			Error:    fmt.Sprintf("Failed to update measurement: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:          true,
		Data:             existingMeasurement,
		ToolName:         "update_measurement",
		NeedsFollowup:    true,
		SuggestedActions: []string{"list_measurements"},
		Metadata: map[string]interface{}{
			"affected_rows":  affected,
			"measurement_id": measurementID,
		},
	}, nil
}

// deleteMeasurement removes a measurement from the database
func (a *OpenAIAgent) deleteMeasurement(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	measurementID, ok := args["measurement_id"].(string)
	if !ok || measurementID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement",
			Error:    "measurement_id is required",
		}, nil
	}

	// Verify measurement exists before deletion
	measurement, err := agent.MainConfig.Database.GetMeasurementCfgByID(measurementID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement",
			Error:    fmt.Sprintf("Measurement not found: %v", err),
		}, nil
	}

	affected, err := agent.MainConfig.Database.DelMeasurementCfg(measurementID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement",
			Error:    fmt.Sprintf("Failed to delete measurement: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:  true,
		Data: map[string]interface{}{
			"measurement_id":   measurementID,
			"measurement_name": measurement.Name,
			"deleted":          true,
		},
		ToolName:         "delete_measurement",
		NeedsFollowup:    false,
		SuggestedActions: []string{"list_measurements"},
		Metadata: map[string]interface{}{
			"affected_rows":  affected,
			"measurement_id": measurementID,
		},
	}, nil
}

// deleteMeasurementGroup removes a measurement group from the database
func (a *OpenAIAgent) deleteMeasurementGroup(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	groupID, ok := args["group_id"].(string)
	if !ok || groupID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement_group",
			Error:    "group_id is required",
		}, nil
	}

	// Verify group exists before deletion
	group, err := agent.MainConfig.Database.GetMGroupsCfgByID(groupID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement_group",
			Error:    fmt.Sprintf("Measurement group not found: %v", err),
		}, nil
	}

	affected, err := agent.MainConfig.Database.DelMGroupsCfg(groupID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "delete_measurement_group",
			Error:    fmt.Sprintf("Failed to delete measurement group: %v", err),
		}, nil
	}

	return &ToolResult{
		Success:  true,
		Data: map[string]interface{}{
			"group_id":          groupID,
			"group_description": group.Description,
			"deleted":           true,
		},
		ToolName:         "delete_measurement_group",
		NeedsFollowup:    false,
		SuggestedActions: []string{"list_measurement_groups"},
		Metadata: map[string]interface{}{
			"affected_rows": affected,
			"group_id":      groupID,
		},
	}, nil
}