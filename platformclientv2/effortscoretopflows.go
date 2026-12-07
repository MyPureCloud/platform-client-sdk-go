package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Effortscoretopflows - Top flows for the filtered window, grouped by panel
type Effortscoretopflows struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Digital - Top digital flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
	Digital *[]Effortscoreflow `json:"digital,omitempty"`

	// Voice - Top voice flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
	Voice *[]Effortscoreflow `json:"voice,omitempty"`

	// DigitalBot - Top digital bot flows, ordered by descending count. Empty when the panel has no qualifying flows; null only if the backend omitted the panel
	DigitalBot *[]Effortscoreflow `json:"digitalBot,omitempty"`

	// Meta - Limits applied to this ranking. Not a panel - do not iterate it as one
	Meta *Effortscoretopflowsmeta `json:"meta,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Effortscoretopflows) SetField(field string, fieldValue interface{}) {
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

func (o Effortscoretopflows) MarshalJSON() ([]byte, error) {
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
	type Alias Effortscoretopflows
	
	return json.Marshal(&struct { 
		Digital *[]Effortscoreflow `json:"digital,omitempty"`
		
		Voice *[]Effortscoreflow `json:"voice,omitempty"`
		
		DigitalBot *[]Effortscoreflow `json:"digitalBot,omitempty"`
		
		Meta *Effortscoretopflowsmeta `json:"meta,omitempty"`
		Alias
	}{ 
		Digital: o.Digital,
		
		Voice: o.Voice,
		
		DigitalBot: o.DigitalBot,
		
		Meta: o.Meta,
		Alias:    (Alias)(o),
	})
}

func (o *Effortscoretopflows) UnmarshalJSON(b []byte) error {
	var EffortscoretopflowsMap map[string]interface{}
	err := json.Unmarshal(b, &EffortscoretopflowsMap)
	if err != nil {
		return err
	}
	
	if Digital, ok := EffortscoretopflowsMap["digital"].([]interface{}); ok {
		DigitalString, _ := json.Marshal(Digital)
		json.Unmarshal(DigitalString, &o.Digital)
	}
	
	if Voice, ok := EffortscoretopflowsMap["voice"].([]interface{}); ok {
		VoiceString, _ := json.Marshal(Voice)
		json.Unmarshal(VoiceString, &o.Voice)
	}
	
	if DigitalBot, ok := EffortscoretopflowsMap["digitalBot"].([]interface{}); ok {
		DigitalBotString, _ := json.Marshal(DigitalBot)
		json.Unmarshal(DigitalBotString, &o.DigitalBot)
	}
	
	if Meta, ok := EffortscoretopflowsMap["meta"].(map[string]interface{}); ok {
		MetaString, _ := json.Marshal(Meta)
		json.Unmarshal(MetaString, &o.Meta)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Effortscoretopflows) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
