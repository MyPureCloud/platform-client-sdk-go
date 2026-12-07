package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Workitemparkdetail
type Workitemparkdetail struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// DateUnpark - The date and time the Workitem will be unparked. It is set only when the Workitem is Parked with Timer. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateUnpark *time.Time `json:"dateUnpark,omitempty"`

	// DateParked - The date and time the Workitem was parked. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateParked *time.Time `json:"dateParked,omitempty"`

	// ParkedBy - The user who parked the Workitem.
	ParkedBy *Userreference `json:"parkedBy,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Workitemparkdetail) SetField(field string, fieldValue interface{}) {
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

func (o Workitemparkdetail) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{ "DateUnpark","DateParked", }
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
	type Alias Workitemparkdetail
	
	DateUnpark := new(string)
	if o.DateUnpark != nil {
		
		*DateUnpark = timeutil.Strftime(o.DateUnpark, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateUnpark = nil
	}
	
	DateParked := new(string)
	if o.DateParked != nil {
		
		*DateParked = timeutil.Strftime(o.DateParked, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateParked = nil
	}
	
	return json.Marshal(&struct { 
		DateUnpark *string `json:"dateUnpark,omitempty"`
		
		DateParked *string `json:"dateParked,omitempty"`
		
		ParkedBy *Userreference `json:"parkedBy,omitempty"`
		Alias
	}{ 
		DateUnpark: DateUnpark,
		
		DateParked: DateParked,
		
		ParkedBy: o.ParkedBy,
		Alias:    (Alias)(o),
	})
}

func (o *Workitemparkdetail) UnmarshalJSON(b []byte) error {
	var WorkitemparkdetailMap map[string]interface{}
	err := json.Unmarshal(b, &WorkitemparkdetailMap)
	if err != nil {
		return err
	}
	
	if dateUnparkString, ok := WorkitemparkdetailMap["dateUnpark"].(string); ok {
		DateUnpark, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateUnparkString)
		o.DateUnpark = &DateUnpark
	}
	
	if dateParkedString, ok := WorkitemparkdetailMap["dateParked"].(string); ok {
		DateParked, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateParkedString)
		o.DateParked = &DateParked
	}
	
	if ParkedBy, ok := WorkitemparkdetailMap["parkedBy"].(map[string]interface{}); ok {
		ParkedByString, _ := json.Marshal(ParkedBy)
		json.Unmarshal(ParkedByString, &o.ParkedBy)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Workitemparkdetail) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
