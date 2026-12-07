package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Businessprocessflowexecution - The details of an execution of a business process flow, including the current values of its output variables.
type Businessprocessflowexecution struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The flow execution ID
	Id *string `json:"id,omitempty"`

	// Name
	Name *string `json:"name,omitempty"`

	// FlowVersion - The version of the flow that was launched.
	FlowVersion *Domainentityref `json:"flowVersion,omitempty"`

	// FlowIsDebug - Whether the flow was launched as a test.
	FlowIsDebug *bool `json:"flowIsDebug,omitempty"`

	// InvokingUser - The user that launched the flow. Not present if an OAuth client launched it with a client credentials grant.
	InvokingUser *Domainentityref `json:"invokingUser,omitempty"`

	// InvokingOauthClient - The OAuth client that made the launch request, if there was one.
	InvokingOauthClient *Domainentityref `json:"invokingOauthClient,omitempty"`

	// FlowInstanceName - The name the launch gave this flow instance, if it gave one.
	FlowInstanceName *string `json:"flowInstanceName,omitempty"`

	// Conversation - The conversation to which this flow execution is related, if the launch named one.
	Conversation *Domainentityref `json:"conversation,omitempty"`

	// DateStarted - The time the flow was launched. Date and time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss.SSSZ
	DateStarted *time.Time `json:"dateStarted,omitempty"`

	// FlowStatus - The flow's running status, which indicates whether the flow is running normally or completed, etc.
	FlowStatus *string `json:"flowStatus,omitempty"`

	// DateEnded - The time the flow ended. Only present once the flow has ended. Date and time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss.SSSZ
	DateEnded *time.Time `json:"dateEnded,omitempty"`

	// FlowOutcomeValue - Whether the flow achieved its outcome. Only present once the flow has ended.
	FlowOutcomeValue *string `json:"flowOutcomeValue,omitempty"`

	// FlowErrorInfo - Additional information if the flow is in error or has failed.
	FlowErrorInfo *Errorbody `json:"flowErrorInfo,omitempty"`

	// OutputData - The current values of the flow's output variables, by variable name, whatever state the flow is in. While the flow is running, they can still change.
	OutputData *map[string]interface{} `json:"outputData,omitempty"`

	// SelfUri - The URI for this object
	SelfUri *string `json:"selfUri,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Businessprocessflowexecution) SetField(field string, fieldValue interface{}) {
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

func (o Businessprocessflowexecution) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{ "DateStarted","DateEnded", }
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
	type Alias Businessprocessflowexecution
	
	DateStarted := new(string)
	if o.DateStarted != nil {
		
		*DateStarted = timeutil.Strftime(o.DateStarted, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateStarted = nil
	}
	
	DateEnded := new(string)
	if o.DateEnded != nil {
		
		*DateEnded = timeutil.Strftime(o.DateEnded, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateEnded = nil
	}
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		Name *string `json:"name,omitempty"`
		
		FlowVersion *Domainentityref `json:"flowVersion,omitempty"`
		
		FlowIsDebug *bool `json:"flowIsDebug,omitempty"`
		
		InvokingUser *Domainentityref `json:"invokingUser,omitempty"`
		
		InvokingOauthClient *Domainentityref `json:"invokingOauthClient,omitempty"`
		
		FlowInstanceName *string `json:"flowInstanceName,omitempty"`
		
		Conversation *Domainentityref `json:"conversation,omitempty"`
		
		DateStarted *string `json:"dateStarted,omitempty"`
		
		FlowStatus *string `json:"flowStatus,omitempty"`
		
		DateEnded *string `json:"dateEnded,omitempty"`
		
		FlowOutcomeValue *string `json:"flowOutcomeValue,omitempty"`
		
		FlowErrorInfo *Errorbody `json:"flowErrorInfo,omitempty"`
		
		OutputData *map[string]interface{} `json:"outputData,omitempty"`
		
		SelfUri *string `json:"selfUri,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		Name: o.Name,
		
		FlowVersion: o.FlowVersion,
		
		FlowIsDebug: o.FlowIsDebug,
		
		InvokingUser: o.InvokingUser,
		
		InvokingOauthClient: o.InvokingOauthClient,
		
		FlowInstanceName: o.FlowInstanceName,
		
		Conversation: o.Conversation,
		
		DateStarted: DateStarted,
		
		FlowStatus: o.FlowStatus,
		
		DateEnded: DateEnded,
		
		FlowOutcomeValue: o.FlowOutcomeValue,
		
		FlowErrorInfo: o.FlowErrorInfo,
		
		OutputData: o.OutputData,
		
		SelfUri: o.SelfUri,
		Alias:    (Alias)(o),
	})
}

func (o *Businessprocessflowexecution) UnmarshalJSON(b []byte) error {
	var BusinessprocessflowexecutionMap map[string]interface{}
	err := json.Unmarshal(b, &BusinessprocessflowexecutionMap)
	if err != nil {
		return err
	}
	
	if Id, ok := BusinessprocessflowexecutionMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if Name, ok := BusinessprocessflowexecutionMap["name"].(string); ok {
		o.Name = &Name
	}
    
	if FlowVersion, ok := BusinessprocessflowexecutionMap["flowVersion"].(map[string]interface{}); ok {
		FlowVersionString, _ := json.Marshal(FlowVersion)
		json.Unmarshal(FlowVersionString, &o.FlowVersion)
	}
	
	if FlowIsDebug, ok := BusinessprocessflowexecutionMap["flowIsDebug"].(bool); ok {
		o.FlowIsDebug = &FlowIsDebug
	}
    
	if InvokingUser, ok := BusinessprocessflowexecutionMap["invokingUser"].(map[string]interface{}); ok {
		InvokingUserString, _ := json.Marshal(InvokingUser)
		json.Unmarshal(InvokingUserString, &o.InvokingUser)
	}
	
	if InvokingOauthClient, ok := BusinessprocessflowexecutionMap["invokingOauthClient"].(map[string]interface{}); ok {
		InvokingOauthClientString, _ := json.Marshal(InvokingOauthClient)
		json.Unmarshal(InvokingOauthClientString, &o.InvokingOauthClient)
	}
	
	if FlowInstanceName, ok := BusinessprocessflowexecutionMap["flowInstanceName"].(string); ok {
		o.FlowInstanceName = &FlowInstanceName
	}
    
	if Conversation, ok := BusinessprocessflowexecutionMap["conversation"].(map[string]interface{}); ok {
		ConversationString, _ := json.Marshal(Conversation)
		json.Unmarshal(ConversationString, &o.Conversation)
	}
	
	if dateStartedString, ok := BusinessprocessflowexecutionMap["dateStarted"].(string); ok {
		DateStarted, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateStartedString)
		o.DateStarted = &DateStarted
	}
	
	if FlowStatus, ok := BusinessprocessflowexecutionMap["flowStatus"].(string); ok {
		o.FlowStatus = &FlowStatus
	}
    
	if dateEndedString, ok := BusinessprocessflowexecutionMap["dateEnded"].(string); ok {
		DateEnded, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateEndedString)
		o.DateEnded = &DateEnded
	}
	
	if FlowOutcomeValue, ok := BusinessprocessflowexecutionMap["flowOutcomeValue"].(string); ok {
		o.FlowOutcomeValue = &FlowOutcomeValue
	}
    
	if FlowErrorInfo, ok := BusinessprocessflowexecutionMap["flowErrorInfo"].(map[string]interface{}); ok {
		FlowErrorInfoString, _ := json.Marshal(FlowErrorInfo)
		json.Unmarshal(FlowErrorInfoString, &o.FlowErrorInfo)
	}
	
	if OutputData, ok := BusinessprocessflowexecutionMap["outputData"].(map[string]interface{}); ok {
		OutputDataString, _ := json.Marshal(OutputData)
		json.Unmarshal(OutputDataString, &o.OutputData)
	}
	
	if SelfUri, ok := BusinessprocessflowexecutionMap["selfUri"].(string); ok {
		o.SelfUri = &SelfUri
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Businessprocessflowexecution) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
