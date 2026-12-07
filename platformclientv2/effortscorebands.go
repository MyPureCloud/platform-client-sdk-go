package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Effortscorebands - Effort score band boundaries for the org
type Effortscorebands struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Min - Lower bound of the score range (inclusive), starts the veryLow band
	Min *float64 `json:"min,omitempty"`

	// VeryLow - Upper bound of the veryLow band (inclusive)
	VeryLow *float64 `json:"veryLow,omitempty"`

	// Low - Upper bound of the low band (inclusive)
	Low *float64 `json:"low,omitempty"`

	// High - Upper bound of the high band (inclusive)
	High *float64 `json:"high,omitempty"`

	// VeryHigh - Upper bound of the veryHigh band (inclusive)
	VeryHigh *float64 `json:"veryHigh,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Effortscorebands) SetField(field string, fieldValue interface{}) {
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

func (o Effortscorebands) MarshalJSON() ([]byte, error) {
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
	type Alias Effortscorebands
	
	return json.Marshal(&struct { 
		Min *float64 `json:"min,omitempty"`
		
		VeryLow *float64 `json:"veryLow,omitempty"`
		
		Low *float64 `json:"low,omitempty"`
		
		High *float64 `json:"high,omitempty"`
		
		VeryHigh *float64 `json:"veryHigh,omitempty"`
		Alias
	}{ 
		Min: o.Min,
		
		VeryLow: o.VeryLow,
		
		Low: o.Low,
		
		High: o.High,
		
		VeryHigh: o.VeryHigh,
		Alias:    (Alias)(o),
	})
}

func (o *Effortscorebands) UnmarshalJSON(b []byte) error {
	var EffortscorebandsMap map[string]interface{}
	err := json.Unmarshal(b, &EffortscorebandsMap)
	if err != nil {
		return err
	}
	
	if Min, ok := EffortscorebandsMap["min"].(float64); ok {
		o.Min = &Min
	}
    
	if VeryLow, ok := EffortscorebandsMap["veryLow"].(float64); ok {
		o.VeryLow = &VeryLow
	}
    
	if Low, ok := EffortscorebandsMap["low"].(float64); ok {
		o.Low = &Low
	}
    
	if High, ok := EffortscorebandsMap["high"].(float64); ok {
		o.High = &High
	}
    
	if VeryHigh, ok := EffortscorebandsMap["veryHigh"].(float64); ok {
		o.VeryHigh = &VeryHigh
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Effortscorebands) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
