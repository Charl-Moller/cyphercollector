package openai

// GetSNMPMonitoringTools returns all available tools for the SNMP monitoring agent
func GetSNMPMonitoringTools() []Tool {
	return []Tool{
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "list_snmp_devices",
				Description: "List all SNMP devices in the monitoring system. Use this FIRST for any device-related queries. Returns comprehensive list of all monitored devices with basic status information.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"status": map[string]interface{}{
							"type":        "string",
							"description": "Filter devices by status (active, inactive, error)",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of devices to return (default: 50)",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_device_details",
				Description: "Get detailed information about a specific SNMP device. Use AFTER listing devices to get comprehensive device configuration and system information.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address from device list",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_device_health",
				Description: "Check the health status and performance metrics of a specific device. Returns connectivity status, response times, and current health indicators.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address to check",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "search_devices",
				Description: "Search for devices matching specific criteria. Use when user asks for devices of specific type, vendor, or with specific characteristics.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":        "string",
							"description": "Search query for device name, description, or type",
						},
						"device_type": map[string]interface{}{
							"type":        "string",
							"description": "Filter by device type (router, switch, server, etc.)",
						},
						"status": map[string]interface{}{
							"type":        "string",
							"description": "Filter by device status (active, inactive, error)",
						},
						"vendor": map[string]interface{}{
							"type":        "string",
							"description": "Filter by device vendor (cisco, hp, juniper, etc.)",
						},
					},
					"required": []string{"query"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_snmp_metrics",
				Description: "Retrieve current SNMP metrics and performance data for a device. Returns real-time monitoring data including interface statistics, system metrics, and performance indicators.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address to get metrics for",
						},
						"metric_type": map[string]interface{}{
							"type":        "string",
							"description": "Type of metrics to retrieve (system, interfaces, performance, all)",
						},
						"timeframe": map[string]interface{}{
							"type":        "string",
							"description": "Time range for metrics (1h, 24h, 7d, 30d)",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "check_connectivity",
				Description: "Test network connectivity and SNMP access to a specific device. Performs comprehensive connectivity tests including ping, SNMP authentication, and protocol verification.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address to test connectivity",
						},
						"test_type": map[string]interface{}{
							"type":        "string",
							"description": "Type of connectivity test (ping, snmp, full)",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "list_influx_servers",
				Description: "List all configured InfluxDB servers and their connection status. Shows database connectivity and storage configuration.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"include_stats": map[string]interface{}{
							"type":        "boolean",
							"description": "Include database statistics and performance metrics",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_network_topology",
				Description: "Discover and analyze network topology using CDP/LLDP and connectivity analysis. Returns network diagram with device relationships and connections.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"discovery_method": map[string]interface{}{
							"type":        "string",
							"description": "Method for topology discovery (cdp, lldp, snmp, all)",
						},
						"depth": map[string]interface{}{
							"type":        "integer",
							"description": "Discovery depth (number of hops from seed devices)",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "analyze_performance",
				Description: "Analyze device and network performance over time. Provides performance insights, trend analysis, and optimization recommendations.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID to analyze (optional - analyzes all devices if not specified)",
						},
						"timeframe": map[string]interface{}{
							"type":        "string",
							"description": "Analysis time window (1h, 24h, 7d, 30d)",
						},
						"metric_focus": map[string]interface{}{
							"type":        "string",
							"description": "Focus area for analysis (cpu, memory, bandwidth, errors, all)",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "recommend_oids",
				Description: "Get intelligent OID recommendations for optimal device monitoring based on device type, vendor, and monitoring goals. Returns prioritized list of OIDs with polling frequencies.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_type": map[string]interface{}{
							"type":        "string",
							"description": "Type of device (router, switch, server, firewall, etc.)",
						},
						"vendor": map[string]interface{}{
							"type":        "string",
							"description": "Device vendor (cisco, hp, juniper, dell, etc.)",
						},
						"monitoring_goals": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Monitoring objectives (performance, capacity, availability, security)",
						},
						"current_oids": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Currently monitored OIDs to avoid duplication",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "create_snmp_metric",
				Description: "Create a new SNMP metric (OID) in the database. Use this to add individual OIDs for monitoring with their configuration. WORKFLOW: Create metrics first, then add them to measurements using their IDs, then group measurements into templates.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique identifier for the metric",
						},
						"field_name": map[string]interface{}{
							"type":        "string",
							"description": "Field name for the metric in InfluxDB",
						},
						"base_oid": map[string]interface{}{
							"type":        "string",
							"description": "SNMP OID (must start with '.' for non-computed metrics)",
						},
						"data_src_type": map[string]interface{}{
							"type":        "string",
							"description": "Data source type (INTEGER, Gauge32, Counter32, Counter64, OCTETSTRING, etc.)",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of what this metric measures",
						},
						"get_rate": map[string]interface{}{
							"type":        "boolean",
							"description": "Calculate rate for counters (true/false)",
						},
						"scale": map[string]interface{}{
							"type":        "number",
							"description": "Scale factor for the metric value",
						},
						"shift": map[string]interface{}{
							"type":        "number",
							"description": "Shift value to add to the metric",
						},
						"is_tag": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether this metric should be used as a tag",
						},
						"extra_data": map[string]interface{}{
							"type":        "string",
							"description": "Extra configuration data (for BITS, ENUM, STRINGPARSER types)",
						},
						"conversion": map[string]interface{}{
							"type":        "number",
							"description": "Conversion mode (0=FLOAT, 1=INTEGER, 2=UNSIGNED, 3=STRING, 4=BOOLEAN)",
						},
					},
					"required": []string{"id", "field_name", "base_oid"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "create_measurement",
				Description: "Create a new measurement (group of metrics) for organizing related SNMP metrics together. IMPORTANT: The 'metrics' array must contain existing SNMP metric IDs (not field names). Use list_snmp_metrics to see available metric IDs before creating measurements. If metrics don't exist, create them first using create_snmp_metric.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique identifier for the measurement",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Display name for the measurement in InfluxDB",
						},
						"get_mode": map[string]interface{}{
							"type":        "string",
							"description": "Collection mode (value, indexed, indexed_it, indexed_mit, indexed_multiple)",
						},
						"freq": map[string]interface{}{
							"type":        "number",
							"description": "Polling frequency in seconds",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of the measurement",
						},
						"index_oid": map[string]interface{}{
							"type":        "string",
							"description": "Index OID for indexed measurements",
						},
						"tag_oid": map[string]interface{}{
							"type":        "string",
							"description": "Tag OID for indexed measurements",
						},
						"index_tag": map[string]interface{}{
							"type":        "string",
							"description": "Index tag name",
						},
						"metrics": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Array of EXISTING metric IDs (not field names) to include in this measurement. These must be IDs of metrics that already exist in the system. Use list_snmp_metrics first to see available metrics.",
						},
					},
					"required": []string{"id", "name"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "create_measurement_group",
				Description: "Create a measurement group (template) that can be applied to devices. Templates allow reusing measurement configurations across multiple devices. IMPORTANT: The 'measurements' array must contain existing measurement IDs. Create measurements first using create_measurement, then group them into templates.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique identifier for the measurement group/template",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of the measurement group",
						},
						"measurements": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Array of measurement IDs to include in this group",
						},
					},
					"required": []string{"id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "apply_template_to_device",
				Description: "Apply a measurement group (template) to a specific device. This configures the device to monitor all measurements in the template.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address to apply the template to",
						},
						"template_id": map[string]interface{}{
							"type":        "string",
							"description": "The measurement group/template ID to apply",
						},
					},
					"required": []string{"device_id", "template_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "run_snmp_test",
				Description: "Test SNMP connectivity and OID availability on a device. Verifies that specific OIDs are accessible and returns test results.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "The device ID/IP address to test",
						},
						"test_oids": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Array of OIDs to test (uses default system OIDs if not specified)",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "list_measurements",
				Description: "List all measurements configured in the system. Shows measurement definitions and their configuration.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"filter": map[string]interface{}{
							"type":        "string",
							"description": "Optional filter criteria for measurements",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "list_metrics",
				Description: "List all SNMP metrics (OIDs) configured in the system. Shows all available metrics with their configuration details.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"filter": map[string]interface{}{
							"type":        "string",
							"description": "Optional filter criteria for metrics",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "list_measurement_groups",
				Description: "List all measurement groups (templates) configured in the system. Shows available templates that can be applied to devices.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"filter": map[string]interface{}{
							"type":        "string",
							"description": "Optional filter criteria for measurement groups",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "create_snmp_device",
				Description: "Create a new SNMP device in the monitoring system. Use this to add new devices for monitoring.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type":        "string",
							"description": "Unique device identifier (typically IP address)",
						},
						"host": map[string]interface{}{
							"type":        "string",
							"description": "Device hostname or IP address",
						},
						"port": map[string]interface{}{
							"type":        "number",
							"description": "SNMP port (default: 161)",
						},
						"snmp_version": map[string]interface{}{
							"type":        "string",
							"description": "SNMP version (1, 2c, 3)",
						},
						"community": map[string]interface{}{
							"type":        "string",
							"description": "SNMP community string (for v1/v2c)",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Device description",
						},
						"freq": map[string]interface{}{
							"type":        "number",
							"description": "Polling frequency in seconds (default: 60)",
						},
						"timeout": map[string]interface{}{
							"type":        "number",
							"description": "SNMP timeout in seconds (default: 5)",
						},
						"retries": map[string]interface{}{
							"type":        "number",
							"description": "Number of retries (default: 3)",
						},
						"device_tag_name": map[string]interface{}{
							"type":        "string",
							"description": "Device tag name for categorization",
						},
						"device_tag_value": map[string]interface{}{
							"type":        "string",
							"description": "Device tag value (device type/category)",
						},
					},
					"required": []string{"id", "host"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "update_snmp_device",
				Description: "Update configuration of an existing SNMP device.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID to update",
						},
						"host": map[string]interface{}{
							"type":        "string",
							"description": "Device hostname or IP address",
						},
						"port": map[string]interface{}{
							"type":        "number",
							"description": "SNMP port",
						},
						"snmp_version": map[string]interface{}{
							"type":        "string",
							"description": "SNMP version (1, 2c, 3)",
						},
						"community": map[string]interface{}{
							"type":        "string",
							"description": "SNMP community string",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Device description",
						},
						"freq": map[string]interface{}{
							"type":        "number",
							"description": "Polling frequency in seconds",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "delete_snmp_device",
				Description: "Remove an SNMP device from the monitoring system.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID to delete",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "update_snmp_metric",
				Description: "Update configuration of an existing SNMP metric.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"metric_id": map[string]interface{}{
							"type":        "string",
							"description": "Metric ID to update",
						},
						"field_name": map[string]interface{}{
							"type":        "string",
							"description": "Field name for the metric in InfluxDB",
						},
						"base_oid": map[string]interface{}{
							"type":        "string",
							"description": "SNMP OID",
						},
						"data_src_type": map[string]interface{}{
							"type":        "string",
							"description": "Data source type",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of the metric",
						},
						"get_rate": map[string]interface{}{
							"type":        "boolean",
							"description": "Calculate rate for counters",
						},
						"scale": map[string]interface{}{
							"type":        "number",
							"description": "Scale factor",
						},
						"shift": map[string]interface{}{
							"type":        "number",
							"description": "Shift value",
						},
						"is_tag": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether this metric should be used as a tag",
						},
					},
					"required": []string{"metric_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "delete_snmp_metric",
				Description: "Delete an SNMP metric from the system.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"metric_id": map[string]interface{}{
							"type":        "string",
							"description": "Metric ID to delete",
						},
					},
					"required": []string{"metric_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "update_measurement",
				Description: "Update configuration of an existing measurement.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"measurement_id": map[string]interface{}{
							"type":        "string",
							"description": "Measurement ID to update",
						},
						"name": map[string]interface{}{
							"type":        "string",
							"description": "Display name for the measurement",
						},
						"get_mode": map[string]interface{}{
							"type":        "string",
							"description": "Collection mode",
						},
						"freq": map[string]interface{}{
							"type":        "number",
							"description": "Polling frequency in seconds",
						},
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description of the measurement",
						},
						"index_oid": map[string]interface{}{
							"type":        "string",
							"description": "Index OID for indexed measurements",
						},
					},
					"required": []string{"measurement_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "delete_measurement",
				Description: "Delete a measurement from the system.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"measurement_id": map[string]interface{}{
							"type":        "string",
							"description": "Measurement ID to delete",
						},
					},
					"required": []string{"measurement_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "delete_measurement_group",
				Description: "Delete a measurement group (template) from the system.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"group_id": map[string]interface{}{
							"type":        "string",
							"description": "Measurement group ID to delete",
						},
					},
					"required": []string{"group_id"},
				},
			},
		},
	}
}