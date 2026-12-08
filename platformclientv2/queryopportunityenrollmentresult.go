package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Queryopportunityenrollmentresult
type Queryopportunityenrollmentresult struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The globally unique identifier for the object.
	Id *string `json:"id,omitempty"`

	// OpportunityId - The ID of the opportunity
	OpportunityId *string `json:"opportunityId,omitempty"`

	// Agent - A reference to the agent who created the enrollment
	Agent *Userreference `json:"agent,omitempty"`

	// Status - The current status of the enrollment
	Status *string `json:"status,omitempty"`

	// Schedule - The schedule on which the enrollment was added when this enrollment was approved
	Schedule *Buschedulereference `json:"schedule,omitempty"`

	// SystemMessageCode - The system-generated message code about enrollment processing results or failures
	SystemMessageCode *string `json:"systemMessageCode,omitempty"`

	// ShiftActivityRuleEvaluation - The evaluation of the shift activity rule for the enrollment. Absent when the evaluation did not run or the business unit mode is off
	ShiftActivityRuleEvaluation *Opportunityshiftactivityruleevaluation `json:"shiftActivityRuleEvaluation,omitempty"`

	// ScheduleChangeConstraintEvaluation - The evaluation of the schedule change constraint for the enrollment. Absent when the evaluation did not run or the business unit mode is off
	ScheduleChangeConstraintEvaluation *Opportunityschedulechangeconstraintevaluation `json:"scheduleChangeConstraintEvaluation,omitempty"`

	// ReviewNote - Supervisor's note explaining the agent's enrollment status change
	ReviewNote *string `json:"reviewNote,omitempty"`

	// DenialCode - The denial code
	DenialCode *string `json:"denialCode,omitempty"`

	// Metadata - The metadata for the enrollment
	Metadata *Queryopportunityenrollmentmetadata `json:"metadata,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Queryopportunityenrollmentresult) SetField(field string, fieldValue interface{}) {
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

func (o Queryopportunityenrollmentresult) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{  }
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
	type Alias Queryopportunityenrollmentresult
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		OpportunityId *string `json:"opportunityId,omitempty"`
		
		Agent *Userreference `json:"agent,omitempty"`
		
		Status *string `json:"status,omitempty"`
		
		Schedule *Buschedulereference `json:"schedule,omitempty"`
		
		SystemMessageCode *string `json:"systemMessageCode,omitempty"`
		
		ShiftActivityRuleEvaluation *Opportunityshiftactivityruleevaluation `json:"shiftActivityRuleEvaluation,omitempty"`
		
		ScheduleChangeConstraintEvaluation *Opportunityschedulechangeconstraintevaluation `json:"scheduleChangeConstraintEvaluation,omitempty"`
		
		ReviewNote *string `json:"reviewNote,omitempty"`
		
		DenialCode *string `json:"denialCode,omitempty"`
		
		Metadata *Queryopportunityenrollmentmetadata `json:"metadata,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		OpportunityId: o.OpportunityId,
		
		Agent: o.Agent,
		
		Status: o.Status,
		
		Schedule: o.Schedule,
		
		SystemMessageCode: o.SystemMessageCode,
		
		ShiftActivityRuleEvaluation: o.ShiftActivityRuleEvaluation,
		
		ScheduleChangeConstraintEvaluation: o.ScheduleChangeConstraintEvaluation,
		
		ReviewNote: o.ReviewNote,
		
		DenialCode: o.DenialCode,
		
		Metadata: o.Metadata,
		Alias:    (Alias)(o),
	})
}

func (o *Queryopportunityenrollmentresult) UnmarshalJSON(b []byte) error {
	var QueryopportunityenrollmentresultMap map[string]interface{}
	err := json.Unmarshal(b, &QueryopportunityenrollmentresultMap)
	if err != nil {
		return err
	}
	
	if Id, ok := QueryopportunityenrollmentresultMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if OpportunityId, ok := QueryopportunityenrollmentresultMap["opportunityId"].(string); ok {
		o.OpportunityId = &OpportunityId
	}
    
	if Agent, ok := QueryopportunityenrollmentresultMap["agent"].(map[string]interface{}); ok {
		AgentString, _ := json.Marshal(Agent)
		json.Unmarshal(AgentString, &o.Agent)
	}
	
	if Status, ok := QueryopportunityenrollmentresultMap["status"].(string); ok {
		o.Status = &Status
	}
    
	if Schedule, ok := QueryopportunityenrollmentresultMap["schedule"].(map[string]interface{}); ok {
		ScheduleString, _ := json.Marshal(Schedule)
		json.Unmarshal(ScheduleString, &o.Schedule)
	}
	
	if SystemMessageCode, ok := QueryopportunityenrollmentresultMap["systemMessageCode"].(string); ok {
		o.SystemMessageCode = &SystemMessageCode
	}
    
	if ShiftActivityRuleEvaluation, ok := QueryopportunityenrollmentresultMap["shiftActivityRuleEvaluation"].(map[string]interface{}); ok {
		ShiftActivityRuleEvaluationString, _ := json.Marshal(ShiftActivityRuleEvaluation)
		json.Unmarshal(ShiftActivityRuleEvaluationString, &o.ShiftActivityRuleEvaluation)
	}
	
	if ScheduleChangeConstraintEvaluation, ok := QueryopportunityenrollmentresultMap["scheduleChangeConstraintEvaluation"].(map[string]interface{}); ok {
		ScheduleChangeConstraintEvaluationString, _ := json.Marshal(ScheduleChangeConstraintEvaluation)
		json.Unmarshal(ScheduleChangeConstraintEvaluationString, &o.ScheduleChangeConstraintEvaluation)
	}
	
	if ReviewNote, ok := QueryopportunityenrollmentresultMap["reviewNote"].(string); ok {
		o.ReviewNote = &ReviewNote
	}
    
	if DenialCode, ok := QueryopportunityenrollmentresultMap["denialCode"].(string); ok {
		o.DenialCode = &DenialCode
	}
    
	if Metadata, ok := QueryopportunityenrollmentresultMap["metadata"].(map[string]interface{}); ok {
		MetadataString, _ := json.Marshal(Metadata)
		json.Unmarshal(MetadataString, &o.Metadata)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Queryopportunityenrollmentresult) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
