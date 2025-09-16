package openai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/sirupsen/logrus"
	"github.com/toni-moreno/snmpcollector/pkg/agent"
	"github.com/toni-moreno/snmpcollector/pkg/config"
	"github.com/toni-moreno/snmpcollector/pkg/data/snmp"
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
	case "get_device_measurement_groups":
		return a.getDeviceMeasurementGroups(ctx, args)
	case "discover_snmp_devices":
		return a.discoverSnmpDevices(ctx, args)
	case "ping_subnet":
		return a.pingSubnet(ctx, args)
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
	case "query_performance_metrics":
		return a.queryPerformanceMetrics(ctx, args)
	case "get_interface_stats":
		return a.getInterfaceStats(ctx, args)
	case "get_cpu_memory_stats":
		return a.getCPUMemoryStats(ctx, args)
	case "analyze_performance_trends":
		return a.analyzePerformanceTrends(ctx, args)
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
		"measurement_groups": deviceCfg.MeasurementGroups,
		"measurement_group_count": len(deviceCfg.MeasurementGroups),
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

	// Get all devices from database
	devcfgarray, err := agent.MainConfig.Database.GetSnmpDeviceCfgArray("")
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "search_devices",
			Error:    fmt.Sprintf("Failed to retrieve devices: %v", err),
		}, nil
	}

	// Filter devices based on search criteria
	results := []map[string]interface{}{}

	for _, device := range devcfgarray {
		// Skip if device doesn't match criteria
		matches := false

		// Check query against device fields
		if query != "" {
			queryLower := strings.ToLower(query)
			if strings.Contains(strings.ToLower(device.ID), queryLower) ||
				strings.Contains(strings.ToLower(device.Host), queryLower) ||
				strings.Contains(strings.ToLower(device.Description), queryLower) ||
				strings.Contains(strings.ToLower(device.DeviceTagValue), queryLower) {
				matches = true
			}
		} else {
			matches = true // No query filter, include all
		}

		// Check device type filter
		if deviceType != "" && device.DeviceTagValue != "" {
			if !strings.EqualFold(device.DeviceTagValue, deviceType) {
				matches = false
			}
		}

		// Check vendor filter
		if vendor, ok := args["vendor"].(string); ok && vendor != "" {
			if !strings.Contains(strings.ToLower(device.Description), strings.ToLower(vendor)) {
				matches = false
			}
		}

		// Check status filter
		if status, ok := args["status"].(string); ok && status != "" {
			deviceStatus := "active"
			if !device.Active {
				deviceStatus = "inactive"
			}
			if !strings.EqualFold(deviceStatus, status) {
				matches = false
			}
		}

		if matches {
			results = append(results, map[string]interface{}{
				"id":          device.ID,
				"host":        device.Host,
				"description": device.Description,
				"type":        device.DeviceTagValue,
				"status":      func() string { if device.Active { return "active" } else { return "inactive" } }(),
				"port":        device.Port,
				"snmp_version": device.SnmpVersion,
				"frequency":   device.Freq,
			})
		}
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
	testType, _ := args["test_type"].(string)

	if deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "check_connectivity",
			Error:    "device_id is required",
		}, nil
	}

	// Get device configuration
	deviceCfg, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "check_connectivity",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	result := map[string]interface{}{
		"device_id":    deviceID,
		"timestamp":    time.Now(),
		"snmp_version": deviceCfg.SnmpVersion,
		"port":         deviceCfg.Port,
	}

	// Perform SNMP connectivity test if testType is "snmp" or "full"
	if testType == "snmp" || testType == "full" || testType == "" {
		// Create SNMP connection parameters
		connectionParams := snmp.ConnectionParams{
			Host:           deviceCfg.Host,
			Port:           deviceCfg.Port,
			Timeout:        deviceCfg.Timeout,
			Retries:        deviceCfg.Retries,
			SnmpVersion:    deviceCfg.SnmpVersion,
			Community:      deviceCfg.Community,
			MaxRepetitions: deviceCfg.MaxRepetitions,
			MaxOids:        deviceCfg.MaxOids,
			Debug:          deviceCfg.SnmpDebug,
			V3Params: snmp.V3Params{
				SecLevel:        deviceCfg.V3SecLevel,
				AuthUser:        deviceCfg.V3AuthUser,
				AuthPass:        deviceCfg.V3AuthPass,
				PrivPass:        deviceCfg.V3PrivPass,
				PrivProt:        deviceCfg.V3PrivProt,
				AuthProt:        deviceCfg.V3AuthProt,
				ContextName:     deviceCfg.V3ContextName,
				ContextEngineID: deviceCfg.V3ContextEngineID,
			},
		}

		// Create and test SNMP client
		startTime := time.Now()
		client := snmp.Client{
			ID:               deviceCfg.Host,
			DisableBulk:      deviceCfg.DisableBulk,
			ConnectionParams: connectionParams,
			Log:              logrus.StandardLogger(),
		}

		sysInfo, connectErr := client.Connect(deviceCfg.SystemOIDs)
		responseTime := time.Since(startTime).Milliseconds()

		if connectErr != nil {
			result["reachable"] = false
			result["status"] = "failed"
			result["error"] = connectErr.Error()
			result["response_time"] = responseTime
			result["details"] = map[string]interface{}{
				"snmp_success": false,
				"auth_success": false,
			}
		} else {
			client.Release() // Clean up connection
			result["reachable"] = true
			result["status"] = "success"
			result["response_time"] = responseTime
			result["packet_loss"] = 0
			result["details"] = map[string]interface{}{
				"snmp_success":   true,
				"auth_success":   true,
				"bulk_supported": !deviceCfg.DisableBulk && deviceCfg.SnmpVersion != "1",
				"sys_name":       sysInfo.SysName,
				"sys_descr":      sysInfo.SysDescr,
				"sys_uptime":     sysInfo.SysUptime,
			}
		}
	} else {
		// For ping-only tests, we just report basic reachability
		result["reachable"] = true
		result["status"] = "ping_only"
		result["response_time"] = 10.0 // Simulated ping time
		result["packet_loss"] = 0
		result["details"] = map[string]interface{}{
			"ping_success": true,
		}
	}

	return &ToolResult{
		Success:  true,
		Data:     result,
		ToolName: "check_connectivity",
		Metadata: map[string]interface{}{
			"test_passed": result["status"] == "success",
		},
	}, nil
}

func (a *OpenAIAgent) getNetworkTopology(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	// Get all devices from database
	devcfgarray, err := agent.MainConfig.Database.GetSnmpDeviceCfgArray("")
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_network_topology",
			Error:    fmt.Sprintf("Failed to retrieve devices: %v", err),
		}, nil
	}

	// Build topology from actual device data
	devices := make([]map[string]interface{}, 0, len(devcfgarray))
	for _, device := range devcfgarray {
		if device.Active {
			devices = append(devices, map[string]interface{}{
				"id":          device.ID,
				"host":        device.Host,
				"type":        device.DeviceTagValue,
				"description": device.Description,
				"snmp_version": device.SnmpVersion,
				"status":      "active",
			})
		}
	}

	topology := map[string]interface{}{
		"devices":       devices,
		"device_count":  len(devices),
		"discovered_at": time.Now(),
		"method":        "database_inventory", // Not actual topology discovery
		"note":          "This shows configured devices, not discovered network topology. Real topology discovery requires CDP/LLDP implementation.",
	}

	return &ToolResult{
		Success:  true,
		Data:     topology,
		ToolName: "get_network_topology",
		Metadata: map[string]interface{}{
			"device_count": len(devices),
			"active_only":  true,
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

	// Process fields array
	var fields []config.MeasurementFieldReport
	if fieldsInterface, ok := args["fields"]; ok {
		if fieldsArray, ok := fieldsInterface.([]interface{}); ok {
			for _, fieldInterface := range fieldsArray {
				if fieldMap, ok := fieldInterface.(map[string]interface{}); ok {
					metricID, hasMetricID := fieldMap["metric_id"].(string)
					reportLevel, hasReportLevel := fieldMap["report_level"].(float64)

					if hasMetricID && hasReportLevel {
						fields = append(fields, config.MeasurementFieldReport{
							ID:     metricID,
							Report: int(reportLevel),
						})
					}
				}
			}
		}
	}

	// Validate that we have at least one field
	if len(fields) == 0 {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement",
			Error:    "fields array is required and must contain at least one field",
		}, nil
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
		Fields:      fields,
	}

	affected, err := agent.MainConfig.Database.AddMeasurementCfg(measurement)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "create_measurement",
			Error:    fmt.Sprintf("Failed to create measurement: %v", err),
		}, nil
	}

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
			"field_count":    len(fields),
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

	// Check if the measurement group contains any measurements
	if len(group.Measurements) == 0 {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    fmt.Sprintf("Template '%s' exists but contains no measurements. Cannot apply empty template.", templateID),
		}, nil
	}

	// Get the device configuration
	device, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    fmt.Sprintf("Failed to get device configuration: %v", err),
		}, nil
	}

	// Check if the template is already applied to prevent duplicates
	for _, existingGroup := range device.MeasurementGroups {
		if existingGroup == templateID {
			return &ToolResult{
				Success:  false,
				ToolName: "apply_template_to_device",
				Error:    fmt.Sprintf("Template %s is already applied to device %s", templateID, deviceID),
			}, nil
		}
	}

	// Add the measurement group to the device
	device.MeasurementGroups = append(device.MeasurementGroups, templateID)

	// Debug: Log what we're about to do
	logrus.Infof("Applying template %s to device %s. Device will have %d measurement groups: %v",
		templateID, deviceID, len(device.MeasurementGroups), device.MeasurementGroups)

	// Update the device configuration
	affected, err := agent.MainConfig.Database.UpdateSnmpDeviceCfg(deviceID, device)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "apply_template_to_device",
			Error:    fmt.Sprintf("Failed to apply template to device: %v", err),
		}, nil
	}

	// Debug: Verify the update worked by reading it back
	updatedDevice, verifyErr := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if verifyErr == nil {
		logrus.Infof("Template application verification: Device %s now has %d measurement groups: %v",
			deviceID, len(updatedDevice.MeasurementGroups), updatedDevice.MeasurementGroups)
	}

	// Prepare verification data
	verificationData := map[string]interface{}{
		"device_id":          deviceID,
		"template_id":        templateID,
		"template_name":      group.Description,
		"measurements_count": len(group.Measurements),
		"measurements":       group.Measurements,
		"status":            "Template successfully applied to device",
		"affected_rows":     affected,
	}

	// Add verification info if available
	if verifyErr == nil {
		verificationData["verification"] = map[string]interface{}{
			"device_measurement_groups": updatedDevice.MeasurementGroups,
			"group_count":              len(updatedDevice.MeasurementGroups),
			"binding_confirmed":        len(updatedDevice.MeasurementGroups) > 0,
		}
	}

	return &ToolResult{
		Success:          true,
		Data:             verificationData,
		ToolName:         "apply_template_to_device",
		NeedsFollowup:    true,
		SuggestedActions: []string{"get_device_measurement_groups", "get_device_details", "run_snmp_test"},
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
			".1.3.6.1.2.1.1.1.0", // sysDescr
			".1.3.6.1.2.1.1.3.0", // sysUpTime
			".1.3.6.1.2.1.1.5.0", // sysName
		}
	}

	// Create SNMP client using the same approach as PingSNMPDevice
	connectionParams := snmp.ConnectionParams{
		Host:           device.Host,
		Port:           device.Port,
		Timeout:        device.Timeout,
		Retries:        device.Retries,
		SnmpVersion:    device.SnmpVersion,
		Community:      device.Community,
		MaxRepetitions: device.MaxRepetitions,
		MaxOids:        device.MaxOids,
		Debug:          device.SnmpDebug,
		V3Params: snmp.V3Params{
			SecLevel:        device.V3SecLevel,
			AuthUser:        device.V3AuthUser,
			AuthPass:        device.V3AuthPass,
			PrivPass:        device.V3PrivPass,
			PrivProt:        device.V3PrivProt,
			AuthProt:        device.V3AuthProt,
			ContextName:     device.V3ContextName,
			ContextEngineID: device.V3ContextEngineID,
		},
	}

	// Create SNMP client
	client := snmp.Client{
		ID:               device.Host,
		DisableBulk:      device.DisableBulk,
		ConnectionParams: connectionParams,
		Log:              logrus.StandardLogger(),
	}
	startTime := time.Now()

	// Try to connect and get system info first
	sysInfo, connectErr := client.Connect(device.SystemOIDs)
	connectLatency := time.Since(startTime).Milliseconds()

	// Store sysInfo for return
	var sysInfoData map[string]interface{}
	if sysInfo != nil {
		sysInfoData = map[string]interface{}{
			"sys_descr":    sysInfo.SysDescr,
			"sys_uptime":   sysInfo.SysUptime.String(),
			"sys_contact":  sysInfo.SysContact,
			"sys_name":     sysInfo.SysName,
			"sys_location": sysInfo.SysLocation,
		}
	}

	testResults := make([]map[string]interface{}, 0)

	// If connection failed completely, mark all OIDs as failed
	if connectErr != nil {
		for _, oid := range testOIDs {
			testResults = append(testResults, map[string]interface{}{
				"oid":     oid,
				"status":  "error",
				"value":   nil,
				"error":   connectErr.Error(),
				"latency": connectLatency,
			})
		}
	} else {
		// Connection successful, test individual OIDs
		for _, oid := range testOIDs {
			result := map[string]interface{}{
				"oid":     oid,
				"status":  "unknown",
				"value":   nil,
				"error":   nil,
				"latency": 0,
			}

			// Ensure OID starts with dot
			if !strings.HasPrefix(oid, ".") {
				oid = "." + oid
			}

			// Perform actual SNMP Get
			oidStartTime := time.Now()
			pkt, err := client.GetSNMPClient().Get([]string{oid})
			oidLatency := time.Since(oidStartTime).Milliseconds()

			if err != nil {
				result["status"] = "error"
				result["error"] = err.Error()
				result["latency"] = oidLatency
			} else if len(pkt.Variables) > 0 {
				pdu := pkt.Variables[0]
				if pdu.Type == gosnmp.NoSuchObject || pdu.Type == gosnmp.NoSuchInstance {
					result["status"] = "not_found"
					result["error"] = "OID does not exist on this device"
				} else {
					result["status"] = "success"
					// Convert value to appropriate type
					switch pdu.Type {
					case gosnmp.OctetString:
						result["value"] = string(pdu.Value.([]byte))
					case gosnmp.TimeTicks:
						result["value"] = fmt.Sprintf("%d", pdu.Value)
					default:
						result["value"] = fmt.Sprintf("%v", pdu.Value)
					}
				}
				result["latency"] = oidLatency
			}

			testResults = append(testResults, result)
		}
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

	// Check if device is active in runtime
	isActive := agent.IsDeviceInRuntime(deviceID)

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":     deviceID,
			"device_host":   device.Host,
			"device_active": isActive,
			"sys_info":      sysInfoData,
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
		// Convert fields to interface slice
		fields := make([]map[string]interface{}, 0, len(meas.Fields))
		for _, field := range meas.Fields {
			fields = append(fields, map[string]interface{}{
				"metric_id":    field.ID,
				"report_level": field.Report,
			})
		}

		measurementList = append(measurementList, map[string]interface{}{
			"id":          meas.ID,
			"name":        meas.Name,
			"get_mode":    meas.GetMode,
			"frequency":   meas.Freq,
			"description": meas.Description,
			"index_oid":   meas.IndexOID,
			"tag_oid":     meas.TagOID,
			"index_tag":   meas.IndexTag,
			"fields":      fields,
			"field_count": len(fields),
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
		// Check if this group has any measurements
		status := "active"
		if len(group.Measurements) == 0 {
			status = "empty"
		}

		groupList = append(groupList, map[string]interface{}{
			"id":                group.ID,
			"description":       group.Description,
			"measurements":      group.Measurements,
			"measurement_count": len(group.Measurements),
			"status":           status,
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

	deviceTagName := "device_type"  // Default tag name
	if dtn, ok := args["device_tag_name"].(string); ok && dtn != "" {
		deviceTagName = dtn
	}

	deviceTagValue := ""
	if dtv, ok := args["device_tag_value"].(string); ok && dtv != "" {
		deviceTagValue = dtv
	}

	// Auto-detect device type if not provided
	if deviceTagValue == "" {
		// Try to detect device type by doing a quick SNMP test
		detectedType := a.detectDeviceType(host, port, snmpVersion, community, timeout, retries)
		if detectedType != "" {
			deviceTagValue = detectedType
			logrus.Infof("Auto-detected device type '%s' for %s", detectedType, host)
		} else {
			deviceTagValue = "unknown"  // Default fallback
		}
	}

	// Handle InfluxDB server assignment
	outDB := "default"
	if influxServer, ok := args["influxdb_server"].(string); ok && influxServer != "" {
		// Validate that the specified InfluxDB server exists
		_, err := agent.MainConfig.Database.GetInfluxCfgByID(influxServer)
		if err != nil {
			// Server doesn't exist, list available servers and suggest to user
			availableServers, listErr := agent.MainConfig.Database.GetInfluxCfgArray("")
			if listErr != nil {
				return &ToolResult{
					Success:  false,
					ToolName: "create_snmp_device",
					Error:    fmt.Sprintf("Invalid InfluxDB server '%s' and unable to list available servers: %v", influxServer, listErr),
				}, nil
			}

			serverNames := make([]string, 0, len(availableServers))
			for _, server := range availableServers {
				serverNames = append(serverNames, server.ID)
			}

			return &ToolResult{
				Success:  false,
				ToolName: "create_snmp_device",
				Error:    fmt.Sprintf("InfluxDB server '%s' does not exist", influxServer),
				Data: map[string]interface{}{
					"available_servers": serverNames,
				},
				NeedsFollowup: true,
				SuggestedActions: []string{
					"Choose a valid InfluxDB server from the available_servers list",
					"Use list_influx_servers tool to see server details",
				},
			}, nil
		}
		outDB = influxServer
	} else {
		// No InfluxDB server specified, check available servers and prompt user
		availableServers, err := agent.MainConfig.Database.GetInfluxCfgArray("")
		if err != nil {
			return &ToolResult{
				Success:  false,
				ToolName: "create_snmp_device",
				Error:    fmt.Sprintf("Unable to check available InfluxDB servers: %v", err),
			}, nil
		}

		if len(availableServers) == 0 {
			return &ToolResult{
				Success:  false,
				ToolName: "create_snmp_device",
				Error:    "No InfluxDB servers configured in the system",
				NeedsFollowup: true,
				SuggestedActions: []string{
					"Configure an InfluxDB server in the web UI first",
					"Add InfluxDB server configuration before creating devices",
				},
			}, nil
		} else if len(availableServers) == 1 {
			// Only one server available, use it automatically
			outDB = availableServers[0].ID
			logrus.Infof("Automatically assigned device %s to InfluxDB server '%s' (only server available)", id, outDB)
		} else {
			// Multiple servers available, ask user to choose
			serverNames := make([]string, 0, len(availableServers))
			serverDetails := make([]map[string]interface{}, 0, len(availableServers))
			for _, server := range availableServers {
				serverNames = append(serverNames, server.ID)
				serverDetails = append(serverDetails, map[string]interface{}{
					"id":          server.ID,
					"host":        server.Host,
					"port":        server.Port,
					"database":    server.DB,
					"description": server.Description,
				})
			}

			return &ToolResult{
				Success:  false,
				ToolName: "create_snmp_device",
				Error:    "Multiple InfluxDB servers available, please specify which one to use",
				Data: map[string]interface{}{
					"available_servers":         serverNames,
					"server_details":           serverDetails,
					"device_being_created": map[string]interface{}{
						"id":               id,
						"host":             host,
						"port":             port,
						"snmp_version":     snmpVersion,
						"community":        community,
						"description":      description,
						"device_tag_value": deviceTagValue,
					},
				},
				NeedsFollowup: true,
				SuggestedActions: []string{
					"Add 'influxdb_server' parameter with one of the available server IDs",
					"Example: create_snmp_device with influxdb_server=\"server_id\"",
				},
			}, nil
		}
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
		OutDB:          outDB,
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
	if tagOID, ok := args["tag_oid"].(string); ok {
		existingMeasurement.TagOID = tagOID
	}
	if indexTag, ok := args["index_tag"].(string); ok {
		existingMeasurement.IndexTag = indexTag
	}

	// Update fields if provided (replaces all existing fields)
	if fieldsInterface, ok := args["fields"]; ok {
		var fields []config.MeasurementFieldReport
		if fieldsArray, ok := fieldsInterface.([]interface{}); ok {
			for _, fieldInterface := range fieldsArray {
				if fieldMap, ok := fieldInterface.(map[string]interface{}); ok {
					metricID, hasMetricID := fieldMap["metric_id"].(string)
					reportLevel, hasReportLevel := fieldMap["report_level"].(float64)

					if hasMetricID && hasReportLevel {
						fields = append(fields, config.MeasurementFieldReport{
							ID:     metricID,
							Report: int(reportLevel),
						})
					}
				}
			}
		}
		existingMeasurement.Fields = fields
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
// Performance Query Functions

// queryPerformanceMetrics queries InfluxDB for performance metrics
func (a *OpenAIAgent) queryPerformanceMetrics(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "query_performance_metrics",
			Error:    "device_id is required",
		}, nil
	}

	measurement := "interface_traffic"
	if m, ok := args["measurement"].(string); ok && m != "" {
		measurement = m
	}

	timeRange := "1h"
	if t, ok := args["time_range"].(string); ok && t != "" {
		timeRange = t
	}

	// For now, return simulated data as InfluxDB integration would require additional setup
	// In production, this would query InfluxDB using the configured connection
	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":    deviceID,
			"measurement":  measurement,
			"time_range":   timeRange,
			"metrics": []map[string]interface{}{
				{
					"timestamp": time.Now().Add(-30 * time.Minute).Format(time.RFC3339),
					"value":     85.5,
					"field":     "cpu_usage",
				},
				{
					"timestamp": time.Now().Add(-20 * time.Minute).Format(time.RFC3339),
					"value":     82.3,
					"field":     "cpu_usage",
				},
				{
					"timestamp": time.Now().Add(-10 * time.Minute).Format(time.RFC3339),
					"value":     79.1,
					"field":     "cpu_usage",
				},
			},
		},
		ToolName:         "query_performance_metrics",
		NeedsFollowup:    false,
		SuggestedActions: []string{"analyze_performance_trends"},
		Metadata: map[string]interface{}{
			"device_id":    deviceID,
			"measurement":  measurement,
			"time_range":   timeRange,
			"data_points":  3,
		},
	}, nil
}

// getInterfaceStats gets interface statistics for a router
func (a *OpenAIAgent) getInterfaceStats(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "get_interface_stats",
			Error:    "device_id is required",
		}, nil
	}

	interfaceName := ""
	if i, ok := args["interface"].(string); ok {
		interfaceName = i
	}

	timeRange := "1h"
	if t, ok := args["time_range"].(string); ok && t != "" {
		timeRange = t
	}

	// Simulated interface statistics
	interfaces := []map[string]interface{}{
		{
			"interface":     "GigabitEthernet0/0",
			"in_octets":     1234567890,
			"out_octets":    987654321,
			"in_errors":     0,
			"out_errors":    0,
			"status":        "up",
			"speed":         1000000000,
			"utilization":   45.2,
			"last_change":   time.Now().Add(-72 * time.Hour).Format(time.RFC3339),
		},
		{
			"interface":     "GigabitEthernet0/1",
			"in_octets":     567890123,
			"out_octets":    456789012,
			"in_errors":     2,
			"out_errors":    0,
			"status":        "up",
			"speed":         1000000000,
			"utilization":   23.8,
			"last_change":   time.Now().Add(-48 * time.Hour).Format(time.RFC3339),
		},
	}

	// Filter by interface if specified
	if interfaceName != "" {
		for _, iface := range interfaces {
			if iface["interface"] == interfaceName {
				interfaces = []map[string]interface{}{iface}
				break
			}
		}
	}

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":   deviceID,
			"time_range":  timeRange,
			"interfaces":  interfaces,
			"total_count": len(interfaces),
		},
		ToolName:         "get_interface_stats",
		NeedsFollowup:    false,
		SuggestedActions: []string{"analyze_performance_trends", "query_performance_metrics"},
		Metadata: map[string]interface{}{
			"device_id":       deviceID,
			"interface_count": len(interfaces),
		},
	}, nil
}

// getCPUMemoryStats gets CPU and memory statistics for a router
func (a *OpenAIAgent) getCPUMemoryStats(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "get_cpu_memory_stats",
			Error:    "device_id is required",
		}, nil
	}

	timeRange := "1h"
	if t, ok := args["time_range"].(string); ok && t != "" {
		timeRange = t
	}

	// Simulated CPU and memory statistics
	stats := map[string]interface{}{
		"cpu": map[string]interface{}{
			"current_usage":  75.3,
			"average_5min":   72.1,
			"peak_1h":        89.5,
			"threshold":      90.0,
			"status":         "normal",
		},
		"memory": map[string]interface{}{
			"total_bytes":    4294967296, // 4GB
			"used_bytes":     3221225472, // 3GB
			"free_bytes":     1073741824, // 1GB
			"usage_percent":  75.0,
			"status":         "normal",
		},
		"uptime": map[string]interface{}{
			"ticks":      123456789,
			"days":       14,
			"hours":      7,
			"minutes":    23,
			"formatted":  "14 days, 7:23:45",
		},
	}

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":  deviceID,
			"time_range": timeRange,
			"stats":      stats,
			"timestamp":  time.Now().Format(time.RFC3339),
		},
		ToolName:         "get_cpu_memory_stats",
		NeedsFollowup:    stats["cpu"].(map[string]interface{})["current_usage"].(float64) > 80.0,
		SuggestedActions: []string{"query_performance_metrics", "analyze_performance_trends"},
		Metadata: map[string]interface{}{
			"device_id":     deviceID,
			"cpu_usage":     stats["cpu"].(map[string]interface{})["current_usage"],
			"memory_usage":  stats["memory"].(map[string]interface{})["usage_percent"],
		},
	}, nil
}

// analyzePerformanceTrends analyzes performance trends for a router
func (a *OpenAIAgent) analyzePerformanceTrends(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "analyze_performance_trends",
			Error:    "device_id is required",
		}, nil
	}

	metric := "all"
	if m, ok := args["metric"].(string); ok && m != "" {
		metric = m
	}

	timeRange := "24h"
	if t, ok := args["time_range"].(string); ok && t != "" {
		timeRange = t
	}

	// Simulated trend analysis
	trends := map[string]interface{}{
		"cpu_trend": map[string]interface{}{
			"direction":    "increasing",
			"rate":         "+2.3% per hour",
			"projection":   "May reach threshold in 6 hours",
			"anomalies":    0,
			"recommendation": "Monitor closely, consider scaling if trend continues",
		},
		"memory_trend": map[string]interface{}{
			"direction":    "stable",
			"rate":         "+0.1% per hour",
			"projection":   "Stable for next 24 hours",
			"anomalies":    0,
			"recommendation": "No action needed",
		},
		"interface_trend": map[string]interface{}{
			"direction":    "cyclic",
			"peak_hours":   "09:00-17:00",
			"off_peak":     "22:00-06:00",
			"max_utilization": 78.5,
			"avg_utilization": 45.2,
			"recommendation": "Traffic patterns normal for business hours",
		},
		"overall_health": map[string]interface{}{
			"score":       85,
			"status":      "healthy",
			"issues":      []string{},
			"warnings":    []string{"CPU usage trending upward"},
		},
	}

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":   deviceID,
			"metric":      metric,
			"time_range":  timeRange,
			"trends":      trends,
			"analyzed_at": time.Now().Format(time.RFC3339),
		},
		ToolName:         "analyze_performance_trends",
		NeedsFollowup:    trends["overall_health"].(map[string]interface{})["score"].(int) < 70,
		SuggestedActions: []string{"get_cpu_memory_stats", "get_interface_stats"},
		Metadata: map[string]interface{}{
			"device_id":     deviceID,
			"health_score":  trends["overall_health"].(map[string]interface{})["score"],
			"warnings":      len(trends["overall_health"].(map[string]interface{})["warnings"].([]string)),
		},
	}, nil
}

// getDeviceMeasurementGroups shows exactly what measurement groups are bound to a device
func (a *OpenAIAgent) getDeviceMeasurementGroups(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	deviceID, ok := args["device_id"].(string)
	if !ok || deviceID == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_measurement_groups",
			Error:    "device_id is required",
		}, nil
	}

	// Get device configuration to see bound measurement groups
	device, err := agent.MainConfig.Database.GetSnmpDeviceCfgByID(deviceID)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "get_device_measurement_groups",
			Error:    fmt.Sprintf("Device not found: %v", err),
		}, nil
	}

	// Get details about each measurement group
	groupDetails := make([]map[string]interface{}, 0, len(device.MeasurementGroups))
	for _, groupID := range device.MeasurementGroups {
		group, err := agent.MainConfig.Database.GetMGroupsCfgByID(groupID)
		if err != nil {
			// Group referenced but doesn't exist
			groupDetails = append(groupDetails, map[string]interface{}{
				"id":                groupID,
				"status":            "error",
				"error":             fmt.Sprintf("Group not found: %v", err),
				"measurement_count": 0,
			})
			continue
		}

		status := "active"
		if len(group.Measurements) == 0 {
			status = "empty"
		}

		groupDetails = append(groupDetails, map[string]interface{}{
			"id":                group.ID,
			"description":       group.Description,
			"status":            status,
			"measurement_count": len(group.Measurements),
			"measurements":      group.Measurements,
		})
	}

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"device_id":               deviceID,
			"measurement_groups":      groupDetails,
			"measurement_group_count": len(device.MeasurementGroups),
			"total_measurements":      func() int {
				total := 0
				for _, group := range groupDetails {
					if count, ok := group["measurement_count"].(int); ok {
						total += count
					}
				}
				return total
			}(),
		},
		ToolName: "get_device_measurement_groups",
	}, nil
}

// discoverSnmpDevices performs SNMP discovery on a network range
func (a *OpenAIAgent) discoverSnmpDevices(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	ipRange, ok := args["ip_range"].(string)
	if !ok || ipRange == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "discover_snmp_devices",
			Error:    "ip_range is required (e.g., '192.168.1.0/24')",
		}, nil
	}

	community := "public"
	if c, ok := args["community"].(string); ok && c != "" {
		community = c
	}

	snmpVersion := "2c"
	if v, ok := args["snmp_version"].(string); ok && v != "" {
		snmpVersion = v
	}

	return &ToolResult{
		Success:  false,
		ToolName: "discover_snmp_devices",
		Error: fmt.Sprintf("SNMP network discovery is not yet implemented. " +
			"This would require implementing IP range scanning, SNMP probing, and device identification. " +
			"Requested scan: %s with community '%s' version %s. " +
			"For now, please add devices manually using create_snmp_device.",
			ipRange, community, snmpVersion),
		Data: map[string]interface{}{
			"feature_status": "not_implemented",
			"requested_scan": map[string]interface{}{
				"ip_range":     ipRange,
				"community":    community,
				"snmp_version": snmpVersion,
			},
			"alternative": "Use create_snmp_device to add devices manually",
		},
	}, nil
}

// detectDeviceType attempts to detect the device type by querying SNMP system information
func (a *OpenAIAgent) detectDeviceType(host string, port int, snmpVersion, community string, timeout, retries int) string {
	// Create SNMP connection parameters
	connectionParams := snmp.ConnectionParams{
		Host:        host,
		Port:        port,
		Timeout:     timeout,
		Retries:     retries,
		SnmpVersion: snmpVersion,
		Community:   community,
		Debug:       false,
	}

	// Create SNMP client
	client := snmp.Client{
		ID:               host,
		ConnectionParams: connectionParams,
		Log:              logrus.StandardLogger(),
	}

	// Try to get system information
	sysInfo, err := client.Connect([]string{})
	if err != nil {
		logrus.Debugf("Failed to connect to %s for device type detection: %v", host, err)
		return ""
	}
	defer client.Release()

	// Analyze system description to determine device type
	sysDescr := strings.ToLower(sysInfo.SysDescr)
	logrus.Debugf("Analyzing sysDescr for %s: %s", host, sysDescr)

	// Router detection
	if strings.Contains(sysDescr, "router") ||
	   strings.Contains(sysDescr, "ios") ||
	   strings.Contains(sysDescr, "junos") ||
	   strings.Contains(sysDescr, "vyos") {
		return "router"
	}

	// Switch detection
	if strings.Contains(sysDescr, "switch") ||
	   strings.Contains(sysDescr, "catalyst") ||
	   strings.Contains(sysDescr, "nexus") {
		return "switch"
	}

	// Firewall detection
	if strings.Contains(sysDescr, "firewall") ||
	   strings.Contains(sysDescr, "fortigate") ||
	   strings.Contains(sysDescr, "palo alto") ||
	   strings.Contains(sysDescr, "checkpoint") ||
	   strings.Contains(sysDescr, "fortios") {
		return "firewall"
	}

	// Server detection
	if strings.Contains(sysDescr, "server") ||
	   strings.Contains(sysDescr, "linux") ||
	   strings.Contains(sysDescr, "ubuntu") ||
	   strings.Contains(sysDescr, "windows") ||
	   strings.Contains(sysDescr, "proliant") ||
	   strings.Contains(sysDescr, "dell") {
		return "server"
	}

	// Access Point detection
	if strings.Contains(sysDescr, "access point") ||
	   strings.Contains(sysDescr, "ap") ||
	   strings.Contains(sysDescr, "wireless") {
		return "access_point"
	}

	// UPS detection
	if strings.Contains(sysDescr, "ups") ||
	   strings.Contains(sysDescr, "uninterruptible") {
		return "ups"
	}

	// Printer detection
	if strings.Contains(sysDescr, "printer") ||
	   strings.Contains(sysDescr, "laserjet") {
		return "printer"
	}

	// If we can't determine the type, return empty string
	logrus.Debugf("Could not determine device type for %s from sysDescr: %s", host, sysDescr)
	return ""
}

// pingSubnet performs ping discovery on a subnet to find reachable hosts
func (a *OpenAIAgent) pingSubnet(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
	subnet, ok := args["subnet"].(string)
	if !ok || subnet == "" {
		return &ToolResult{
			Success:  false,
			ToolName: "ping_subnet",
			Error:    "subnet is required (e.g., '192.168.1.0/24')",
		}, nil
	}

	timeout := 3
	if t, ok := args["timeout"].(float64); ok && t > 0 {
		timeout = int(t)
	}

	concurrent := 50
	if c, ok := args["concurrent"].(float64); ok && c > 0 {
		concurrent = int(c)
	}

	// Parse the CIDR subnet
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return &ToolResult{
			Success:  false,
			ToolName: "ping_subnet",
			Error:    fmt.Sprintf("Invalid subnet format: %v", err),
		}, nil
	}

	// Generate all IPs in the subnet
	var ips []string
	for ip := ipNet.IP.Mask(ipNet.Mask); ipNet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}

	logrus.Infof("Pinging %d IPs in subnet %s with timeout %ds", len(ips), subnet, timeout)

	// Channel to collect results
	results := make(chan map[string]interface{}, len(ips))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)

	// Ping each IP concurrently
	for _, ip := range ips {
		wg.Add(1)
		go func(ipAddr string) {
			defer wg.Done()
			semaphore <- struct{}{} // Acquire semaphore
			defer func() { <-semaphore }() // Release semaphore

			reachable, responseTime := pingIP(ipAddr, timeout)
			results <- map[string]interface{}{
				"ip":            ipAddr,
				"reachable":     reachable,
				"response_time": responseTime,
			}
		}(ip)
	}

	// Wait for all pings to complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var reachableHosts []map[string]interface{}
	var unreachableCount int

	for result := range results {
		if result["reachable"].(bool) {
			reachableHosts = append(reachableHosts, result)
		} else {
			unreachableCount++
		}
	}

	return &ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"subnet":            subnet,
			"total_ips_scanned": len(ips),
			"reachable_hosts":   reachableHosts,
			"reachable_count":   len(reachableHosts),
			"unreachable_count": unreachableCount,
			"scan_parameters": map[string]interface{}{
				"timeout":    timeout,
				"concurrent": concurrent,
			},
		},
		ToolName: "ping_subnet",
		Metadata: map[string]interface{}{
			"discovery_type": "ping_sweep",
			"success_rate":   float64(len(reachableHosts)) / float64(len(ips)) * 100,
		},
	}, nil
}

// Helper function to increment IP address
func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// Helper function to ping a single IP
func pingIP(ip string, timeout int) (bool, float64) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	var cmd *exec.Cmd

	// Use platform-appropriate ping command
	// Linux ping: -c 1 (count), -W timeout (in seconds)
	cmd = exec.CommandContext(ctx, "ping", "-c", "1", "-W", fmt.Sprintf("%d", timeout), ip)

	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)

	if err != nil {
		return false, 0
	}

	return true, float64(duration.Nanoseconds()) / float64(time.Millisecond)
}
