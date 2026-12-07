package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Effortscorecontributors - Effort driver contribution percentages that sum to 100
type Effortscorecontributors struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// ElapsedTime - Percentage contribution of elapsed time to effort
	ElapsedTime *float64 `json:"elapsedTime,omitempty"`

	// WaitTime - Percentage contribution of wait time to effort
	WaitTime *float64 `json:"waitTime,omitempty"`

	// WastedEffort - Percentage contribution of wasted effort
	WastedEffort *float64 `json:"wastedEffort,omitempty"`

	// SwitchTransfers - Percentage contribution of switches and transfers to effort
	SwitchTransfers *float64 `json:"switchTransfers,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Effortscorecontributors) SetField(field string, fieldValue interface{}) {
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

func (o Effortscorecontributors) MarshalJSON() ([]byte, error) {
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
	type Alias Effortscorecontributors
	
	return json.Marshal(&struct { 
		ElapsedTime *float64 `json:"elapsedTime,omitempty"`
		
		WaitTime *float64 `json:"waitTime,omitempty"`
		
		WastedEffort *float64 `json:"wastedEffort,omitempty"`
		
		SwitchTransfers *float64 `json:"switchTransfers,omitempty"`
		Alias
	}{ 
		ElapsedTime: o.ElapsedTime,
		
		WaitTime: o.WaitTime,
		
		WastedEffort: o.WastedEffort,
		
		SwitchTransfers: o.SwitchTransfers,
		Alias:    (Alias)(o),
	})
}

func (o *Effortscorecontributors) UnmarshalJSON(b []byte) error {
	var EffortscorecontributorsMap map[string]interface{}
	err := json.Unmarshal(b, &EffortscorecontributorsMap)
	if err != nil {
		return err
	}
	
	if ElapsedTime, ok := EffortscorecontributorsMap["elapsedTime"].(float64); ok {
		o.ElapsedTime = &ElapsedTime
	}
    
	if WaitTime, ok := EffortscorecontributorsMap["waitTime"].(float64); ok {
		o.WaitTime = &WaitTime
	}
    
	if WastedEffort, ok := EffortscorecontributorsMap["wastedEffort"].(float64); ok {
		o.WastedEffort = &WastedEffort
	}
    
	if SwitchTransfers, ok := EffortscorecontributorsMap["switchTransfers"].(float64); ok {
		o.SwitchTransfers = &SwitchTransfers
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Effortscorecontributors) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
