package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Journeyviewchartmetric - A metric to measure within the chart
type Journeyviewchartmetric struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The unique identifier of the metric within the chart
	Id *string `json:"id,omitempty"`

	// ElementId - The element in the list of elements which the metric is measuring
	ElementId *string `json:"elementId,omitempty"`

	// Aggregate - How to aggregate the given element, defaults to CustomerCount
	Aggregate *string `json:"aggregate,omitempty"`

	// DisplayLabel - A display label for the metric
	DisplayLabel *string `json:"displayLabel,omitempty"`

	// Attribute - Attribute name
	Attribute *string `json:"attribute,omitempty"`

	// IsSecondaryAxis - If true, this metric is plotted on the secondary (right) Y-axis
	IsSecondaryAxis *bool `json:"isSecondaryAxis,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Journeyviewchartmetric) SetField(field string, fieldValue interface{}) {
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

func (o Journeyviewchartmetric) MarshalJSON() ([]byte, error) {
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
	type Alias Journeyviewchartmetric
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		ElementId *string `json:"elementId,omitempty"`
		
		Aggregate *string `json:"aggregate,omitempty"`
		
		DisplayLabel *string `json:"displayLabel,omitempty"`
		
		Attribute *string `json:"attribute,omitempty"`
		
		IsSecondaryAxis *bool `json:"isSecondaryAxis,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		ElementId: o.ElementId,
		
		Aggregate: o.Aggregate,
		
		DisplayLabel: o.DisplayLabel,
		
		Attribute: o.Attribute,
		
		IsSecondaryAxis: o.IsSecondaryAxis,
		Alias:    (Alias)(o),
	})
}

func (o *Journeyviewchartmetric) UnmarshalJSON(b []byte) error {
	var JourneyviewchartmetricMap map[string]interface{}
	err := json.Unmarshal(b, &JourneyviewchartmetricMap)
	if err != nil {
		return err
	}
	
	if Id, ok := JourneyviewchartmetricMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if ElementId, ok := JourneyviewchartmetricMap["elementId"].(string); ok {
		o.ElementId = &ElementId
	}
    
	if Aggregate, ok := JourneyviewchartmetricMap["aggregate"].(string); ok {
		o.Aggregate = &Aggregate
	}
    
	if DisplayLabel, ok := JourneyviewchartmetricMap["displayLabel"].(string); ok {
		o.DisplayLabel = &DisplayLabel
	}
    
	if Attribute, ok := JourneyviewchartmetricMap["attribute"].(string); ok {
		o.Attribute = &Attribute
	}
    
	if IsSecondaryAxis, ok := JourneyviewchartmetricMap["isSecondaryAxis"].(bool); ok {
		o.IsSecondaryAxis = &IsSecondaryAxis
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Journeyviewchartmetric) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
