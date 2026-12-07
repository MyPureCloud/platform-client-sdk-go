package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Campaigndiagnosticcurrentstate
type Campaigndiagnosticcurrentstate struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Campaign - The campaign for which this is the current diagnostic state
	Campaign *Addressableentityref `json:"campaign,omitempty"`

	// Date - The timestamp when this state was captured. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	Date *time.Time `json:"date,omitempty"`

	// Division - The division this campaign belongs to
	Division *Addressableentityref `json:"division,omitempty"`

	// CampaignStatus - The current status of the campaign
	CampaignStatus *string `json:"campaignStatus,omitempty"`

	// DialingMode - The dialing mode of the campaign
	DialingMode *string `json:"dialingMode,omitempty"`

	// AlwaysRunning - Whether this campaign is set to always run
	AlwaysRunning *bool `json:"alwaysRunning,omitempty"`

	// ConfiguredAbandonRate - The configured abandon rate for this campaign
	ConfiguredAbandonRate *float64 `json:"configuredAbandonRate,omitempty"`

	// InSchedule - Whether the campaign is executed by Schedule
	InSchedule *bool `json:"inSchedule,omitempty"`

	// InSequence - Whether the campaign is part of a sequence
	InSequence *bool `json:"inSequence,omitempty"`

	// WaitingForAgents - Whether the campaign is waiting for agents
	WaitingForAgents *bool `json:"waitingForAgents,omitempty"`

	// WaitingForContacts - Whether the campaign is waiting for contacts
	WaitingForContacts *bool `json:"waitingForContacts,omitempty"`

	// WaitingForLines - Whether the campaign is waiting for lines
	WaitingForLines *bool `json:"waitingForLines,omitempty"`

	// WarnThresholdCPS - Whether the campaign is at the warning threshold for calls per second
	WarnThresholdCPS *bool `json:"warnThresholdCPS,omitempty"`

	// WarnMaxCallsPerAgentAlarm - Whether the campaign triggered the max calls per agent alarm
	WarnMaxCallsPerAgentAlarm *bool `json:"warnMaxCallsPerAgentAlarm,omitempty"`

	// ConfiguredCallsPerAgent - The configured calls per agent for this campaign
	ConfiguredCallsPerAgent *float64 `json:"configuredCallsPerAgent,omitempty"`

	// SharedList - Whether the contact list is shared across campaigns
	SharedList *bool `json:"sharedList,omitempty"`

	// OperationalAlert - Operational alert for this campaign is ON
	OperationalAlert *bool `json:"operationalAlert,omitempty"`

	// ConfigurationAlert - Configuration alert for this campaign is ON
	ConfigurationAlert *bool `json:"configurationAlert,omitempty"`

	// RelativeWeight - Relative weight of this campaign in dynamic line balancing
	RelativeWeight *int `json:"relativeWeight,omitempty"`

	// OutboundLineCount - The number of outbound lines to be concurrently dialed
	OutboundLineCount *int `json:"outboundLineCount,omitempty"`

	// ValidationReport - Structured validation results categorized into informational messages, operational alerts, and configuration alerts
	ValidationReport *Campaigndiagnosticvalidationreport `json:"validationReport,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Campaigndiagnosticcurrentstate) SetField(field string, fieldValue interface{}) {
	// Get Value object for field
	target := reflect.ValueOf(o)
	targetField := reflect.Indirect(target).FieldByName(field)

	// Set value
	if fieldValue != nil {
		targetField.Set(reflect.ValueOf(fieldValue))
	} else {
		// Must create a new Value (creates **type) then get its element (*type), which will be nil pointer of the appropriate type
		x := reflect.Indirect(reflect.New(targetField.Type()))
		targetField.Set(x)
	}

	// Add field to set field names list
	if o.SetFieldNames == nil {
		o.SetFieldNames = make(map[string]bool)
	}
	o.SetFieldNames[field] = true
}

func (o Campaigndiagnosticcurrentstate) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{ "Date", }
		localDateTimeFields := []string{  }
		dateFields := []string{  }

		// Construct object
		newObj := make(map[string]interface{})
		for fieldName := range o.SetFieldNames {
			// Get initial field value
			fieldValue := val.FieldByName(fieldName).Interface()

			// Apply value formatting overrides
			if fieldValue == nil || reflect.ValueOf(fieldValue).IsNil()  {
				// Do nothing. Just catching this case to avoid trying to custom serialize a nil value
			} else if contains(dateTimeFields, fieldName) {
				fieldValue = timeutil.Strftime(toTime(fieldValue), "%Y-%m-%dT%H:%M:%S.%fZ")
			} else if contains(localDateTimeFields, fieldName) {
				fieldValue = timeutil.Strftime(toTime(fieldValue), "%Y-%m-%dT%H:%M:%S.%f")
			} else if contains(dateFields, fieldName) {
				fieldValue = timeutil.Strftime(toTime(fieldValue), "%Y-%m-%d")
			}

			// Assign value to field using JSON tag name
			newObj[getFieldName(reflect.TypeOf(&o), fieldName)] = fieldValue
		}

		// Marshal and return dynamically constructed interface
		return json.Marshal(newObj)
	}

	// Redundant initialization to avoid unused import errors for models with no Time values
	_  = timeutil.Timedelta{}
	type Alias Campaigndiagnosticcurrentstate
	
	Date := new(string)
	if o.Date != nil {
		
		*Date = timeutil.Strftime(o.Date, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		Date = nil
	}
	
	return json.Marshal(&struct { 
		Campaign *Addressableentityref `json:"campaign,omitempty"`
		
		Date *string `json:"date,omitempty"`
		
		Division *Addressableentityref `json:"division,omitempty"`
		
		CampaignStatus *string `json:"campaignStatus,omitempty"`
		
		DialingMode *string `json:"dialingMode,omitempty"`
		
		AlwaysRunning *bool `json:"alwaysRunning,omitempty"`
		
		ConfiguredAbandonRate *float64 `json:"configuredAbandonRate,omitempty"`
		
		InSchedule *bool `json:"inSchedule,omitempty"`
		
		InSequence *bool `json:"inSequence,omitempty"`
		
		WaitingForAgents *bool `json:"waitingForAgents,omitempty"`
		
		WaitingForContacts *bool `json:"waitingForContacts,omitempty"`
		
		WaitingForLines *bool `json:"waitingForLines,omitempty"`
		
		WarnThresholdCPS *bool `json:"warnThresholdCPS,omitempty"`
		
		WarnMaxCallsPerAgentAlarm *bool `json:"warnMaxCallsPerAgentAlarm,omitempty"`
		
		ConfiguredCallsPerAgent *float64 `json:"configuredCallsPerAgent,omitempty"`
		
		SharedList *bool `json:"sharedList,omitempty"`
		
		OperationalAlert *bool `json:"operationalAlert,omitempty"`
		
		ConfigurationAlert *bool `json:"configurationAlert,omitempty"`
		
		RelativeWeight *int `json:"relativeWeight,omitempty"`
		
		OutboundLineCount *int `json:"outboundLineCount,omitempty"`
		
		ValidationReport *Campaigndiagnosticvalidationreport `json:"validationReport,omitempty"`
		Alias
	}{ 
		Campaign: o.Campaign,
		
		Date: Date,
		
		Division: o.Division,
		
		CampaignStatus: o.CampaignStatus,
		
		DialingMode: o.DialingMode,
		
		AlwaysRunning: o.AlwaysRunning,
		
		ConfiguredAbandonRate: o.ConfiguredAbandonRate,
		
		InSchedule: o.InSchedule,
		
		InSequence: o.InSequence,
		
		WaitingForAgents: o.WaitingForAgents,
		
		WaitingForContacts: o.WaitingForContacts,
		
		WaitingForLines: o.WaitingForLines,
		
		WarnThresholdCPS: o.WarnThresholdCPS,
		
		WarnMaxCallsPerAgentAlarm: o.WarnMaxCallsPerAgentAlarm,
		
		ConfiguredCallsPerAgent: o.ConfiguredCallsPerAgent,
		
		SharedList: o.SharedList,
		
		OperationalAlert: o.OperationalAlert,
		
		ConfigurationAlert: o.ConfigurationAlert,
		
		RelativeWeight: o.RelativeWeight,
		
		OutboundLineCount: o.OutboundLineCount,
		
		ValidationReport: o.ValidationReport,
		Alias:    (Alias)(o),
	})
}

func (o *Campaigndiagnosticcurrentstate) UnmarshalJSON(b []byte) error {
	var CampaigndiagnosticcurrentstateMap map[string]interface{}
	err := json.Unmarshal(b, &CampaigndiagnosticcurrentstateMap)
	if err != nil {
		return err
	}
	
	if Campaign, ok := CampaigndiagnosticcurrentstateMap["campaign"].(map[string]interface{}); ok {
		CampaignString, _ := json.Marshal(Campaign)
		json.Unmarshal(CampaignString, &o.Campaign)
	}
	
	if dateString, ok := CampaigndiagnosticcurrentstateMap["date"].(string); ok {
		Date, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateString)
		o.Date = &Date
	}
	
	if Division, ok := CampaigndiagnosticcurrentstateMap["division"].(map[string]interface{}); ok {
		DivisionString, _ := json.Marshal(Division)
		json.Unmarshal(DivisionString, &o.Division)
	}
	
	if CampaignStatus, ok := CampaigndiagnosticcurrentstateMap["campaignStatus"].(string); ok {
		o.CampaignStatus = &CampaignStatus
	}
    
	if DialingMode, ok := CampaigndiagnosticcurrentstateMap["dialingMode"].(string); ok {
		o.DialingMode = &DialingMode
	}
    
	if AlwaysRunning, ok := CampaigndiagnosticcurrentstateMap["alwaysRunning"].(bool); ok {
		o.AlwaysRunning = &AlwaysRunning
	}
    
	if ConfiguredAbandonRate, ok := CampaigndiagnosticcurrentstateMap["configuredAbandonRate"].(float64); ok {
		o.ConfiguredAbandonRate = &ConfiguredAbandonRate
	}
    
	if InSchedule, ok := CampaigndiagnosticcurrentstateMap["inSchedule"].(bool); ok {
		o.InSchedule = &InSchedule
	}
    
	if InSequence, ok := CampaigndiagnosticcurrentstateMap["inSequence"].(bool); ok {
		o.InSequence = &InSequence
	}
    
	if WaitingForAgents, ok := CampaigndiagnosticcurrentstateMap["waitingForAgents"].(bool); ok {
		o.WaitingForAgents = &WaitingForAgents
	}
    
	if WaitingForContacts, ok := CampaigndiagnosticcurrentstateMap["waitingForContacts"].(bool); ok {
		o.WaitingForContacts = &WaitingForContacts
	}
    
	if WaitingForLines, ok := CampaigndiagnosticcurrentstateMap["waitingForLines"].(bool); ok {
		o.WaitingForLines = &WaitingForLines
	}
    
	if WarnThresholdCPS, ok := CampaigndiagnosticcurrentstateMap["warnThresholdCPS"].(bool); ok {
		o.WarnThresholdCPS = &WarnThresholdCPS
	}
    
	if WarnMaxCallsPerAgentAlarm, ok := CampaigndiagnosticcurrentstateMap["warnMaxCallsPerAgentAlarm"].(bool); ok {
		o.WarnMaxCallsPerAgentAlarm = &WarnMaxCallsPerAgentAlarm
	}
    
	if ConfiguredCallsPerAgent, ok := CampaigndiagnosticcurrentstateMap["configuredCallsPerAgent"].(float64); ok {
		o.ConfiguredCallsPerAgent = &ConfiguredCallsPerAgent
	}
    
	if SharedList, ok := CampaigndiagnosticcurrentstateMap["sharedList"].(bool); ok {
		o.SharedList = &SharedList
	}
    
	if OperationalAlert, ok := CampaigndiagnosticcurrentstateMap["operationalAlert"].(bool); ok {
		o.OperationalAlert = &OperationalAlert
	}
    
	if ConfigurationAlert, ok := CampaigndiagnosticcurrentstateMap["configurationAlert"].(bool); ok {
		o.ConfigurationAlert = &ConfigurationAlert
	}
    
	if RelativeWeight, ok := CampaigndiagnosticcurrentstateMap["relativeWeight"].(float64); ok {
		RelativeWeightInt := int(RelativeWeight)
		o.RelativeWeight = &RelativeWeightInt
	}
	
	if OutboundLineCount, ok := CampaigndiagnosticcurrentstateMap["outboundLineCount"].(float64); ok {
		OutboundLineCountInt := int(OutboundLineCount)
		o.OutboundLineCount = &OutboundLineCountInt
	}
	
	if ValidationReport, ok := CampaigndiagnosticcurrentstateMap["validationReport"].(map[string]interface{}); ok {
		ValidationReportString, _ := json.Marshal(ValidationReport)
		json.Unmarshal(ValidationReportString, &o.ValidationReport)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Campaigndiagnosticcurrentstate) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
