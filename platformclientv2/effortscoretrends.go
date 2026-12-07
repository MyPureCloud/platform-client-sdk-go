package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Effortscoretrends - Per-day effort score trends for the filtered window with dates and score aligned by position
type Effortscoretrends struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Dates - Dates for each day in the filtered window
	Dates *[]time.Time `json:"dates,omitempty"`

	// Score - Per-day average effort score
	Score *[]int `json:"score,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Effortscoretrends) SetField(field string, fieldValue interface{}) {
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

func (o Effortscoretrends) MarshalJSON() ([]byte, error) {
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
	type Alias Effortscoretrends
	
	return json.Marshal(&struct { 
		Dates *[]time.Time `json:"dates,omitempty"`
		
		Score *[]int `json:"score,omitempty"`
		Alias
	}{ 
		Dates: o.Dates,
		
		Score: o.Score,
		Alias:    (Alias)(o),
	})
}

func (o *Effortscoretrends) UnmarshalJSON(b []byte) error {
	var EffortscoretrendsMap map[string]interface{}
	err := json.Unmarshal(b, &EffortscoretrendsMap)
	if err != nil {
		return err
	}
	
	if Dates, ok := EffortscoretrendsMap["dates"].([]interface{}); ok {
		DatesString, _ := json.Marshal(Dates)
		json.Unmarshal(DatesString, &o.Dates)
	}
	
	if Score, ok := EffortscoretrendsMap["score"].([]interface{}); ok {
		ScoreString, _ := json.Marshal(Score)
		json.Unmarshal(ScoreString, &o.Score)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Effortscoretrends) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
