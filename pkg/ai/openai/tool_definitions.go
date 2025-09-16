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
				Description: "Create a new measurement (group of metrics) for organizing related SNMP metrics together. IMPORTANT: The 'fields' array must contain objects with metric_id (existing metric ID) and report_level (integer: 0=never, 1=on change, 2=always). Use list_snmp_metrics to find available metric IDs. If metrics don't exist, create them first using create_snmp_metric.",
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
							"description": "Index OID for indexed measurements (required for indexed modes)",
						},
						"tag_oid": map[string]interface{}{
							"type":        "string",
							"description": "Tag OID for indexed_it measurements",
						},
						"index_tag": map[string]interface{}{
							"type":        "string",
							"description": "Tag name for indexed measurements (required for indexed modes)",
						},
						"fields": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"metric_id": map[string]interface{}{
										"type":        "string",
										"description": "Existing metric ID from list_snmp_metrics",
									},
									"report_level": map[string]interface{}{
										"type":        "number",
										"description": "Report level: 0=never report, 1=report on change, 2=always report",
									},
								},
								"required": []string{"metric_id", "report_level"},
							},
							"description": "Array of field objects containing existing metric IDs and their report levels",
						},
					},
					"required": []string{"id", "name", "get_mode", "freq", "fields"},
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
				Description: "List all measurements configured in the system. Shows measurement definitions, their configuration, and all associated metric fields with report levels.",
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
							"description": "Device tag name for categorization (default: 'device_type'). Used to group devices by type for template assignment.",
						},
						"device_tag_value": map[string]interface{}{
							"type":        "string",
							"description": "Device tag value indicating the device type (router, switch, firewall, server, etc.). Auto-detected from SNMP if not provided. Common values: router, switch, firewall, server, access_point, ups, printer, unknown.",
						},
						"influxdb_server": map[string]interface{}{
							"type":        "string",
							"description": "InfluxDB server ID to assign this device to. If not specified and multiple servers are available, you will be prompted to choose one. Use list_influx_servers to see available servers.",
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
				Description: "Update configuration of an existing measurement. Can update basic properties and/or associated metric fields. IMPORTANT: When updating fields, provide the complete fields array with metric_id and report_level for each field.",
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
						"tag_oid": map[string]interface{}{
							"type":        "string",
							"description": "Tag OID for indexed_it measurements",
						},
						"index_tag": map[string]interface{}{
							"type":        "string",
							"description": "Tag name for indexed measurements",
						},
						"fields": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"metric_id": map[string]interface{}{
										"type":        "string",
										"description": "Existing metric ID from list_snmp_metrics",
									},
									"report_level": map[string]interface{}{
										"type":        "number",
										"description": "Report level: 0=never report, 1=report on change, 2=always report",
									},
								},
								"required": []string{"metric_id", "report_level"},
							},
							"description": "Array of field objects containing existing metric IDs and their report levels (replaces all existing fields)",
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
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "query_performance_metrics",
				Description: "Query router performance metrics from InfluxDB for a specific device and time range. Returns performance data including CPU usage, memory utilization, bandwidth, and other key metrics.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID/IP address to query metrics for",
						},
						"time_start": map[string]interface{}{
							"type":        "string",
							"description": "Start time for query (RFC3339 format, e.g., '2023-12-01T00:00:00Z')",
						},
						"time_end": map[string]interface{}{
							"type":        "string",
							"description": "End time for query (RFC3339 format, e.g., '2023-12-01T23:59:59Z')",
						},
						"metrics": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "string",
							},
							"description": "Specific metrics to query (cpu_usage, memory_usage, bandwidth_in, bandwidth_out, interface_utilization, etc.)",
						},
					},
					"required": []string{"device_id", "time_start", "time_end"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_interface_stats",
				Description: "Retrieve detailed interface statistics for a specific device from InfluxDB. Returns interface utilization, packet counts, error rates, and operational status.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID/IP address to get interface stats for",
						},
						"interface_name": map[string]interface{}{
							"type":        "string",
							"description": "Specific interface name (optional - returns all interfaces if not specified)",
						},
						"time_range": map[string]interface{}{
							"type":        "string",
							"description": "Time range for stats (1h, 24h, 7d, 30d)",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_cpu_memory_stats",
				Description: "Retrieve CPU and memory utilization statistics for a device from InfluxDB. Returns detailed system resource usage metrics over time.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID/IP address to get system stats for",
						},
						"time_range": map[string]interface{}{
							"type":        "string",
							"description": "Time range for stats (1h, 24h, 7d, 30d)",
						},
						"include_trends": map[string]interface{}{
							"type":        "boolean",
							"description": "Include trend analysis in the results",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "analyze_performance_trends",
				Description: "Analyze performance trends for a device or set of devices over time. Provides insights into performance patterns, bottlenecks, and recommendations for optimization.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID to analyze (optional - analyzes all devices if not specified)",
						},
						"time_range": map[string]interface{}{
							"type":        "string",
							"description": "Time range for trend analysis (24h, 7d, 30d, 90d)",
						},
						"focus_area": map[string]interface{}{
							"type":        "string",
							"description": "Focus area for analysis (cpu, memory, bandwidth, latency, all)",
						},
						"threshold_alerts": map[string]interface{}{
							"type":        "boolean",
							"description": "Include threshold breach analysis and alerting recommendations",
						},
					},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "get_device_measurement_groups",
				Description: "Show exactly which measurement groups are bound to a specific device, including their status and measurement counts. Use this to debug measurement group binding issues.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"device_id": map[string]interface{}{
							"type":        "string",
							"description": "Device ID to check measurement group bindings for",
						},
					},
					"required": []string{"device_id"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "discover_snmp_devices",
				Description: "Discover SNMP-enabled devices on a network range by scanning IPs and identifying responding devices. Currently not implemented - use create_snmp_device to add devices manually.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"ip_range": map[string]interface{}{
							"type":        "string",
							"description": "IP range to scan (e.g., '192.168.1.0/24', '10.0.0.0/16')",
						},
						"community": map[string]interface{}{
							"type":        "string",
							"description": "SNMP community string to use for discovery (default: 'public')",
						},
						"snmp_version": map[string]interface{}{
							"type":        "string",
							"description": "SNMP version to use (1, 2c, 3) - default: 2c",
						},
					},
					"required": []string{"ip_range"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionDef{
				Name:        "ping_subnet",
				Description: "Scan a subnet using ping to discover reachable IP addresses. Use this before SNMP discovery to identify which hosts are online and worth testing.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"subnet": map[string]interface{}{
							"type":        "string",
							"description": "Subnet to scan in CIDR notation (e.g., '192.168.1.0/24', '10.0.0.0/16')",
						},
						"timeout": map[string]interface{}{
							"type":        "number",
							"description": "Ping timeout in seconds (default: 3)",
						},
						"concurrent": map[string]interface{}{
							"type":        "number",
							"description": "Number of concurrent ping operations (default: 50)",
						},
					},
					"required": []string{"subnet"},
				},
			},
		},
	}
}