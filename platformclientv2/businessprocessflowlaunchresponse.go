package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Businessprocessflowlaunchresponse - Response object from launching a business process flow.
type Businessprocessflowlaunchresponse struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The flow execution ID
	Id *string `json:"id,omitempty"`

	// Name
	Name *string `json:"name,omitempty"`

	// FlowVersion - The version of the flow that launched
	FlowVersion *Domainentityref `json:"flowVersion,omitempty"`

	// FlowInstanceName - If available, the execution name for this flow instance. Execution names can be given when launching workflows and business process flows at the time of launch.
	FlowInstanceName *string `json:"flowInstanceName,omitempty"`

	// Conversation - The conversation to which this flow execution is related
	Conversation *Domainentityref `json:"conversation,omitempty"`

	// SelfUri - The URI for this object
	SelfUri *string `json:"selfUri,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Businessprocessflowlaunchresponse) SetField(field string, fieldValue interface{}) {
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

func (o Businessprocessflowlaunchresponse) MarshalJSON() ([]byte, error) {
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
	type Alias Businessprocessflowlaunchresponse
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		Name *string `json:"name,omitempty"`
		
		FlowVersion *Domainentityref `json:"flowVersion,omitempty"`
		
		FlowInstanceName *string `json:"flowInstanceName,omitempty"`
		
		Conversation *Domainentityref `json:"conversation,omitempty"`
		
		SelfUri *string `json:"selfUri,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		Name: o.Name,
		
		FlowVersion: o.FlowVersion,
		
		FlowInstanceName: o.FlowInstanceName,
		
		Conversation: o.Conversation,
		
		SelfUri: o.SelfUri,
		Alias:    (Alias)(o),
	})
}

func (o *Businessprocessflowlaunchresponse) UnmarshalJSON(b []byte) error {
	var BusinessprocessflowlaunchresponseMap map[string]interface{}
	err := json.Unmarshal(b, &BusinessprocessflowlaunchresponseMap)
	if err != nil {
		return err
	}
	
	if Id, ok := BusinessprocessflowlaunchresponseMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if Name, ok := BusinessprocessflowlaunchresponseMap["name"].(string); ok {
		o.Name = &Name
	}
    
	if FlowVersion, ok := BusinessprocessflowlaunchresponseMap["flowVersion"].(map[string]interface{}); ok {
		FlowVersionString, _ := json.Marshal(FlowVersion)
		json.Unmarshal(FlowVersionString, &o.FlowVersion)
	}
	
	if FlowInstanceName, ok := BusinessprocessflowlaunchresponseMap["flowInstanceName"].(string); ok {
		o.FlowInstanceName = &FlowInstanceName
	}
    
	if Conversation, ok := BusinessprocessflowlaunchresponseMap["conversation"].(map[string]interface{}); ok {
		ConversationString, _ := json.Marshal(Conversation)
		json.Unmarshal(ConversationString, &o.Conversation)
	}
	
	if SelfUri, ok := BusinessprocessflowlaunchresponseMap["selfUri"].(string); ok {
		o.SelfUri = &SelfUri
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Businessprocessflowlaunchresponse) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
