package recommendation

import (
	"fmt"
	"strings"
	"time"
)

// OIDCatalogEntry represents an entry in the OID knowledge base
type OIDCatalogEntry struct {
	OID                string                 `json:"oid"`
	Name               string                 `json:"name"`
	Description        string                 `json:"description"`
	Category           string                 `json:"category"`
	DataType           string                 `json:"data_type"`
	Units              string                 `json:"units,omitempty"`
	DeviceTypes        []string               `json:"device_types"`
	Vendors            []string               `json:"vendors"`
	MIBModule          string                 `json:"mib_module"`
	PollingFrequency   int                    `json:"polling_frequency"`
	PerformanceImpact  string                 `json:"performance_impact"`
	Criticality        string                 `json:"criticality"`
	MonitoringGoals    []string               `json:"monitoring_goals"`
	Dependencies       []string               `json:"dependencies,omitempty"`
	ConversionFactor   float64                `json:"conversion_factor,omitempty"`
	ThresholdDefaults  map[string]interface{} `json:"threshold_defaults,omitempty"`
	IsTableOID         bool                   `json:"is_table_oid"`
	TableIndexOID      string                 `json:"table_index_oid,omitempty"`
	VendorSpecific     bool                   `json:"vendor_specific"`
	RequiredCapability string                 `json:"required_capability,omitempty"`
	Examples           []OIDExample           `json:"examples,omitempty"`
}

// OIDExample provides example values and use cases for an OID
type OIDExample struct {
	Value       string `json:"value"`
	Description string `json:"description"`
	Context     string `json:"context"`
}

// OIDCatalog manages the knowledge base of SNMP OIDs
type OIDCatalog struct {
	entries map[string]*OIDCatalogEntry
	indexes map[string][]string // category -> OID list, vendor -> OID list, etc.
}

// NewOIDCatalog creates a new OID catalog with default entries
func NewOIDCatalog() *OIDCatalog {
	catalog := &OIDCatalog{
		entries: make(map[string]*OIDCatalogEntry),
		indexes: make(map[string][]string),
	}
	
	catalog.loadDefaultOIDs()
	catalog.buildIndexes()
	
	return catalog
}

// loadDefaultOIDs loads the default OID knowledge base
func (c *OIDCatalog) loadDefaultOIDs() {
	// Standard System MIB OIDs
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.1.0",
		Name:              "sysDescr",
		Description:       "A textual description of the entity including hardware, OS, and networking software",
		Category:          "system",
		DataType:          "string",
		DeviceTypes:       []string{"router", "switch", "firewall", "server", "printer", "ups"},
		Vendors:           []string{"*"}, // Universal
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  3600, // Once per hour
		PerformanceImpact: "very_low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"inventory", "documentation"},
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.2.0",
		Name:              "sysObjectID",
		Description:       "The vendor's authoritative identification of the network management subsystem",
		Category:          "system",
		DataType:          "oid",
		DeviceTypes:       []string{"router", "switch", "firewall", "server", "printer", "ups"},
		Vendors:           []string{"*"},
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "very_low",
		Criticality:       "high",
		MonitoringGoals:   []string{"inventory", "classification"},
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.3.0",
		Name:              "sysUpTime",
		Description:       "Time since the network management portion of the system was last re-initialized",
		Category:          "system",
		DataType:          "timeticks",
		Units:             "centiseconds",
		DeviceTypes:       []string{"router", "switch", "firewall", "server"},
		Vendors:           []string{"*"},
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  300, // 5 minutes
		PerformanceImpact: "low",
		Criticality:       "high",
		MonitoringGoals:   []string{"availability", "reliability"},
		ThresholdDefaults: map[string]interface{}{
			"restart_threshold": 300, // Alert if uptime < 5 minutes
		},
		VendorSpecific: false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.4.0",
		Name:              "sysContact",
		Description:       "The textual identification of the contact person for this managed node",
		Category:          "system",
		DataType:          "string",
		DeviceTypes:       []string{"router", "switch", "firewall", "server"},
		Vendors:           []string{"*"},
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "very_low",
		Criticality:       "low",
		MonitoringGoals:   []string{"documentation"},
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.5.0",
		Name:              "sysName",
		Description:       "An administratively-assigned name for this managed node",
		Category:          "system",
		DataType:          "string",
		DeviceTypes:       []string{"router", "switch", "firewall", "server"},
		Vendors:           []string{"*"},
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "very_low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"inventory", "documentation"},
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.1.6.0",
		Name:              "sysLocation",
		Description:       "The physical location of this node",
		Category:          "system",
		DataType:          "string",
		DeviceTypes:       []string{"router", "switch", "firewall", "server"},
		Vendors:           []string{"*"},
		MIBModule:         "SNMPv2-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "very_low",
		Criticality:       "low",
		MonitoringGoals:   []string{"documentation", "inventory"},
		VendorSpecific:    false,
	})

	// Interface Statistics (IF-MIB)
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.1",
		Name:              "ifIndex",
		Description:       "A unique value, greater than zero, for each interface",
		Category:          "interface",
		DataType:          "integer",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  300,
		PerformanceImpact: "low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"capacity", "performance"},
		IsTableOID:        true,
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.2",
		Name:              "ifDescr",
		Description:       "A textual string containing information about the interface",
		Category:          "interface",
		DataType:          "string",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"inventory", "documentation"},
		IsTableOID:        true,
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.5",
		Name:              "ifSpeed",
		Description:       "An estimate of the interface's current bandwidth in bits per second",
		Category:          "interface",
		DataType:          "gauge",
		Units:             "bits per second",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  3600,
		PerformanceImpact: "low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"capacity", "planning"},
		IsTableOID:        true,
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.8",
		Name:              "ifOperStatus",
		Description:       "The current operational state of the interface",
		Category:          "interface",
		DataType:          "integer",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  60, // 1 minute for operational status
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"availability", "fault_management"},
		IsTableOID:        true,
		ThresholdDefaults: map[string]interface{}{
			"down_alert": 2, // Alert when status is down(2)
		},
		VendorSpecific: false,
		Examples: []OIDExample{
			{Value: "1", Description: "up", Context: "Interface is operational"},
			{Value: "2", Description: "down", Context: "Interface is not operational"},
			{Value: "3", Description: "testing", Context: "Interface is in test mode"},
		},
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.10",
		Name:              "ifInOctets",
		Description:       "The total number of octets received on the interface",
		Category:          "interface",
		DataType:          "counter",
		Units:             "octets",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  60, // 1 minute for traffic stats
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "capacity", "billing"},
		IsTableOID:        true,
		VendorSpecific:    false,
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.2.1.2.2.1.16",
		Name:              "ifOutOctets",
		Description:       "The total number of octets transmitted out of the interface",
		Category:          "interface",
		DataType:          "counter",
		Units:             "octets",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"*"},
		MIBModule:         "IF-MIB",
		PollingFrequency:  60,
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "capacity", "billing"},
		IsTableOID:        true,
		VendorSpecific:    false,
	})

	// Cisco-specific OIDs
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.9.2.1.58.0",
		Name:              "avgBusy5",
		Description:       "5 minute exponentially-decayed moving average of the CPU busy percentage",
		Category:          "performance",
		DataType:          "integer",
		Units:             "percent",
		DeviceTypes:       []string{"router", "switch"},
		Vendors:           []string{"cisco"},
		MIBModule:         "CISCO-PROCESS-MIB",
		PollingFrequency:  300, // 5 minutes
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "fault_management"},
		VendorSpecific:    true,
		ThresholdDefaults: map[string]interface{}{
			"warning":  80,
			"critical": 95,
		},
		RequiredCapability: "cisco_cpu_monitoring",
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.9.9.13.1.3.1.3",
		Name:              "ciscoMemoryPoolUsed",
		Description:       "Indicates the number of bytes from the memory pool that are currently in use",
		Category:          "performance",
		DataType:          "gauge",
		Units:             "bytes",
		DeviceTypes:       []string{"router", "switch"},
		Vendors:           []string{"cisco"},
		MIBModule:         "CISCO-MEMORY-POOL-MIB",
		PollingFrequency:  300,
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "capacity"},
		IsTableOID:        true,
		VendorSpecific:    true,
		RequiredCapability: "cisco_memory_monitoring",
	})

	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.9.9.13.1.3.1.5",
		Name:              "ciscoMemoryPoolFree",
		Description:       "Indicates the number of bytes from the memory pool that are currently unused",
		Category:          "performance",
		DataType:          "gauge",
		Units:             "bytes",
		DeviceTypes:       []string{"router", "switch"},
		Vendors:           []string{"cisco"},
		MIBModule:         "CISCO-MEMORY-POOL-MIB",
		PollingFrequency:  300,
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "capacity"},
		IsTableOID:        true,
		VendorSpecific:    true,
		RequiredCapability: "cisco_memory_monitoring",
	})

	// HP/Aruba OIDs
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.11.2.14.11.5.1.9.6.1.0",
		Name:              "hpSwitchCpuStat",
		Description:       "CPU utilization as a percentage over the last minute",
		Category:          "performance",
		DataType:          "integer",
		Units:             "percent",
		DeviceTypes:       []string{"switch"},
		Vendors:           []string{"hp", "aruba"},
		MIBModule:         "HP-ICF-CHASSIS",
		PollingFrequency:  300,
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "fault_management"},
		VendorSpecific:    true,
		ThresholdDefaults: map[string]interface{}{
			"warning":  80,
			"critical": 95,
		},
		RequiredCapability: "hp_cpu_monitoring",
	})

	// Juniper OIDs
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.2636.3.1.13.1.8",
		Name:              "jnxOperatingCPU",
		Description:       "The CPU utilization in percentage of this subject",
		Category:          "performance",
		DataType:          "gauge",
		Units:             "percent",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"juniper"},
		MIBModule:         "JUNIPER-MIB",
		PollingFrequency:  300,
		PerformanceImpact: "medium",
		Criticality:       "high",
		MonitoringGoals:   []string{"performance", "fault_management"},
		IsTableOID:        true,
		VendorSpecific:    true,
		ThresholdDefaults: map[string]interface{}{
			"warning":  80,
			"critical": 95,
		},
		RequiredCapability: "juniper_cpu_monitoring",
	})

	// Temperature monitoring OIDs
	c.addOID(&OIDCatalogEntry{
		OID:               "1.3.6.1.4.1.9.9.13.1.3.1.3.1",
		Name:              "ciscoEnvMonTemperatureValue",
		Description:       "The current temperature measured by this sensor",
		Category:          "environmental",
		DataType:          "gauge",
		Units:             "celsius",
		DeviceTypes:       []string{"router", "switch", "firewall"},
		Vendors:           []string{"cisco"},
		MIBModule:         "CISCO-ENVMON-MIB",
		PollingFrequency:  600, // 10 minutes
		PerformanceImpact: "low",
		Criticality:       "medium",
		MonitoringGoals:   []string{"environmental", "fault_management"},
		IsTableOID:        true,
		VendorSpecific:    true,
		ThresholdDefaults: map[string]interface{}{
			"warning":  70,
			"critical": 85,
		},
		RequiredCapability: "cisco_environmental_monitoring",
	})
}

// addOID adds an OID entry to the catalog
func (c *OIDCatalog) addOID(entry *OIDCatalogEntry) {
	c.entries[entry.OID] = entry
}

// buildIndexes creates indexes for fast lookup
func (c *OIDCatalog) buildIndexes() {
	// Clear existing indexes
	c.indexes = make(map[string][]string)
	
	for oid, entry := range c.entries {
		// Index by category
		categoryKey := fmt.Sprintf("category:%s", entry.Category)
		c.indexes[categoryKey] = append(c.indexes[categoryKey], oid)
		
		// Index by device types
		for _, deviceType := range entry.DeviceTypes {
			deviceKey := fmt.Sprintf("device:%s", deviceType)
			c.indexes[deviceKey] = append(c.indexes[deviceKey], oid)
		}
		
		// Index by vendors
		for _, vendor := range entry.Vendors {
			vendorKey := fmt.Sprintf("vendor:%s", vendor)
			c.indexes[vendorKey] = append(c.indexes[vendorKey], oid)
		}
		
		// Index by monitoring goals
		for _, goal := range entry.MonitoringGoals {
			goalKey := fmt.Sprintf("goal:%s", goal)
			c.indexes[goalKey] = append(c.indexes[goalKey], oid)
		}
		
		// Index by criticality
		criticalityKey := fmt.Sprintf("criticality:%s", entry.Criticality)
		c.indexes[criticalityKey] = append(c.indexes[criticalityKey], oid)
		
		// Index by performance impact
		impactKey := fmt.Sprintf("impact:%s", entry.PerformanceImpact)
		c.indexes[impactKey] = append(c.indexes[impactKey], oid)
	}
}

// GetOID retrieves an OID entry by OID string
func (c *OIDCatalog) GetOID(oid string) (*OIDCatalogEntry, bool) {
	entry, exists := c.entries[oid]
	return entry, exists
}

// GetByDeviceType returns OIDs suitable for a specific device type
func (c *OIDCatalog) GetByDeviceType(deviceType string) []*OIDCatalogEntry {
	return c.getEntriesByIndex(fmt.Sprintf("device:%s", strings.ToLower(deviceType)))
}

// GetByVendor returns OIDs suitable for a specific vendor
func (c *OIDCatalog) GetByVendor(vendor string) []*OIDCatalogEntry {
	vendor = strings.ToLower(vendor)
	// Get vendor-specific OIDs
	vendorOIDs := c.getEntriesByIndex(fmt.Sprintf("vendor:%s", vendor))
	
	// Also include universal OIDs
	universalOIDs := c.getEntriesByIndex("vendor:*")
	
	// Combine and deduplicate
	seen := make(map[string]bool)
	var result []*OIDCatalogEntry
	
	for _, entry := range vendorOIDs {
		if !seen[entry.OID] {
			result = append(result, entry)
			seen[entry.OID] = true
		}
	}
	
	for _, entry := range universalOIDs {
		if !seen[entry.OID] {
			result = append(result, entry)
			seen[entry.OID] = true
		}
	}
	
	return result
}

// GetByCategory returns OIDs in a specific category
func (c *OIDCatalog) GetByCategory(category string) []*OIDCatalogEntry {
	return c.getEntriesByIndex(fmt.Sprintf("category:%s", strings.ToLower(category)))
}

// GetByMonitoringGoal returns OIDs that support a specific monitoring goal
func (c *OIDCatalog) GetByMonitoringGoal(goal string) []*OIDCatalogEntry {
	return c.getEntriesByIndex(fmt.Sprintf("goal:%s", strings.ToLower(goal)))
}

// GetRecommendations returns recommended OIDs based on criteria
func (c *OIDCatalog) GetRecommendations(deviceType, vendor string, goals []string, maxImpact string) []*OIDCatalogEntry {
	var candidates []*OIDCatalogEntry
	
	// Start with device type specific OIDs
	if deviceType != "" {
		candidates = c.GetByDeviceType(deviceType)
	} else {
		// Get all OIDs if no device type specified
		for _, entry := range c.entries {
			candidates = append(candidates, entry)
		}
	}
	
	// Filter by vendor if specified
	if vendor != "" && vendor != "*" {
		candidates = c.filterByVendor(candidates, vendor)
	}
	
	// Filter by monitoring goals if specified
	if len(goals) > 0 {
		candidates = c.filterByGoals(candidates, goals)
	}
	
	// Filter by performance impact
	if maxImpact != "" {
		candidates = c.filterByMaxImpact(candidates, maxImpact)
	}
	
	// Sort by criticality and performance impact
	return c.sortRecommendations(candidates)
}

// Helper methods
func (c *OIDCatalog) getEntriesByIndex(key string) []*OIDCatalogEntry {
	oids, exists := c.indexes[key]
	if !exists {
		return []*OIDCatalogEntry{}
	}
	
	var entries []*OIDCatalogEntry
	for _, oid := range oids {
		if entry, exists := c.entries[oid]; exists {
			entries = append(entries, entry)
		}
	}
	
	return entries
}

func (c *OIDCatalog) filterByVendor(candidates []*OIDCatalogEntry, vendor string) []*OIDCatalogEntry {
	vendor = strings.ToLower(vendor)
	var filtered []*OIDCatalogEntry
	
	for _, entry := range candidates {
		// Include if vendor matches or is universal
		for _, entryVendor := range entry.Vendors {
			if entryVendor == "*" || strings.ToLower(entryVendor) == vendor {
				filtered = append(filtered, entry)
				break
			}
		}
	}
	
	return filtered
}

func (c *OIDCatalog) filterByGoals(candidates []*OIDCatalogEntry, goals []string) []*OIDCatalogEntry {
	var filtered []*OIDCatalogEntry
	
	// Convert goals to lowercase for comparison
	goalMap := make(map[string]bool)
	for _, goal := range goals {
		goalMap[strings.ToLower(goal)] = true
	}
	
	for _, entry := range candidates {
		// Include if any monitoring goal matches
		for _, entryGoal := range entry.MonitoringGoals {
			if goalMap[strings.ToLower(entryGoal)] {
				filtered = append(filtered, entry)
				break
			}
		}
	}
	
	return filtered
}

func (c *OIDCatalog) filterByMaxImpact(candidates []*OIDCatalogEntry, maxImpact string) []*OIDCatalogEntry {
	impactLevels := map[string]int{
		"very_low": 1,
		"low":      2,
		"medium":   3,
		"high":     4,
		"very_high": 5,
	}
	
	maxLevel, exists := impactLevels[maxImpact]
	if !exists {
		return candidates // Return all if invalid impact level
	}
	
	var filtered []*OIDCatalogEntry
	for _, entry := range candidates {
		entryLevel, exists := impactLevels[entry.PerformanceImpact]
		if !exists {
			entryLevel = 3 // Default to medium if not specified
		}
		
		if entryLevel <= maxLevel {
			filtered = append(filtered, entry)
		}
	}
	
	return filtered
}

func (c *OIDCatalog) sortRecommendations(candidates []*OIDCatalogEntry) []*OIDCatalogEntry {
	// Sort by criticality (high first) then by performance impact (low first)
	criticalityOrder := map[string]int{"high": 3, "medium": 2, "low": 1}
	impactOrder := map[string]int{"very_low": 1, "low": 2, "medium": 3, "high": 4, "very_high": 5}
	
	// Simple sort implementation - could be improved with sort.Slice
	for i := 0; i < len(candidates)-1; i++ {
		for j := i + 1; j < len(candidates); j++ {
			a, b := candidates[i], candidates[j]
			
			aCriticality := criticalityOrder[a.Criticality]
			bCriticality := criticalityOrder[b.Criticality]
			
			if aCriticality < bCriticality {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			} else if aCriticality == bCriticality {
				aImpact := impactOrder[a.PerformanceImpact]
				bImpact := impactOrder[b.PerformanceImpact]
				
				if aImpact > bImpact {
					candidates[i], candidates[j] = candidates[j], candidates[i]
				}
			}
		}
	}
	
	return candidates
}

// GetCategories returns all available categories
func (c *OIDCatalog) GetCategories() []string {
	categories := make(map[string]bool)
	for _, entry := range c.entries {
		categories[entry.Category] = true
	}
	
	var result []string
	for category := range categories {
		result = append(result, category)
	}
	
	return result
}

// GetVendors returns all supported vendors
func (c *OIDCatalog) GetVendors() []string {
	vendors := make(map[string]bool)
	for _, entry := range c.entries {
		for _, vendor := range entry.Vendors {
			if vendor != "*" {
				vendors[vendor] = true
			}
		}
	}
	
	var result []string
	for vendor := range vendors {
		result = append(result, vendor)
	}
	
	return result
}

// GetDeviceTypes returns all supported device types
func (c *OIDCatalog) GetDeviceTypes() []string {
	deviceTypes := make(map[string]bool)
	for _, entry := range c.entries {
		for _, deviceType := range entry.DeviceTypes {
			deviceTypes[deviceType] = true
		}
	}
	
	var result []string
	for deviceType := range deviceTypes {
		result = append(result, deviceType)
	}
	
	return result
}

// GetMonitoringGoals returns all available monitoring goals
func (c *OIDCatalog) GetMonitoringGoals() []string {
	goals := make(map[string]bool)
	for _, entry := range c.entries {
		for _, goal := range entry.MonitoringGoals {
			goals[goal] = true
		}
	}
	
	var result []string
	for goal := range goals {
		result = append(result, goal)
	}
	
	return result
}