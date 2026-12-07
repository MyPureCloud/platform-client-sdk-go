package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Sentimentitemduration
type Sentimentitemduration struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Milliseconds - The duration of the phrase in milliseconds
	Milliseconds *int `json:"milliseconds,omitempty"`

	// WordCount - The words count of the phrase
	WordCount *int `json:"wordCount,omitempty"`

	// CharacterCount - The characters count of the phrase
	CharacterCount *int `json:"characterCount,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Sentimentitemduration) SetField(field string, fieldValue interface{}) {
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

func (o Sentimentitemduration) MarshalJSON() ([]byte, error) {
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
	type Alias Sentimentitemduration
	
	return json.Marshal(&struct { 
		Milliseconds *int `json:"milliseconds,omitempty"`
		
		WordCount *int `json:"wordCount,omitempty"`
		
		CharacterCount *int `json:"characterCount,omitempty"`
		Alias
	}{ 
		Milliseconds: o.Milliseconds,
		
		WordCount: o.WordCount,
		
		CharacterCount: o.CharacterCount,
		Alias:    (Alias)(o),
	})
}

func (o *Sentimentitemduration) UnmarshalJSON(b []byte) error {
	var SentimentitemdurationMap map[string]interface{}
	err := json.Unmarshal(b, &SentimentitemdurationMap)
	if err != nil {
		return err
	}
	
	if Milliseconds, ok := SentimentitemdurationMap["milliseconds"].(float64); ok {
		MillisecondsInt := int(Milliseconds)
		o.Milliseconds = &MillisecondsInt
	}
	
	if WordCount, ok := SentimentitemdurationMap["wordCount"].(float64); ok {
		WordCountInt := int(WordCount)
		o.WordCount = &WordCountInt
	}
	
	if CharacterCount, ok := SentimentitemdurationMap["characterCount"].(float64); ok {
		CharacterCountInt := int(CharacterCount)
		o.CharacterCount = &CharacterCountInt
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Sentimentitemduration) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
