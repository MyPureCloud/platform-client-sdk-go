package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Anomalyeventsummary
type Anomalyeventsummary struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// MetricName - The metric that was being monitored by the rule that triggered the alert.
	MetricName *string `json:"metricName,omitempty"`

	// QueueName - The queue that was being monitored by the rule that triggered the alert.
	QueueName *string `json:"queueName,omitempty"`

	// MediaType - The media type that was being monitored by the rule that triggred the alert.
	MediaType *string `json:"mediaType,omitempty"`

	// ExpectedValue - The expected value of the metric.
	ExpectedValue *float64 `json:"expectedValue,omitempty"`

	// ActualValue - The reported value of the metric at the time the alert was triggred.
	ActualValue *float64 `json:"actualValue,omitempty"`

	// AnomalyScore - The reported score at the time the alert was triggered.
	AnomalyScore *float64 `json:"anomalyScore,omitempty"`

	// MetricValueType - The value type of the metric monitored in the event.
	MetricValueType *string `json:"metricValueType,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Anomalyeventsummary) SetField(field string, fieldValue interface{}) {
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

func (o Anomalyeventsummary) MarshalJSON() ([]byte, error) {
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
	type Alias Anomalyeventsummary
	
	return json.Marshal(&struct { 
		MetricName *string `json:"metricName,omitempty"`
		
		QueueName *string `json:"queueName,omitempty"`
		
		MediaType *string `json:"mediaType,omitempty"`
		
		ExpectedValue *float64 `json:"expectedValue,omitempty"`
		
		ActualValue *float64 `json:"actualValue,omitempty"`
		
		AnomalyScore *float64 `json:"anomalyScore,omitempty"`
		
		MetricValueType *string `json:"metricValueType,omitempty"`
		Alias
	}{ 
		MetricName: o.MetricName,
		
		QueueName: o.QueueName,
		
		MediaType: o.MediaType,
		
		ExpectedValue: o.ExpectedValue,
		
		ActualValue: o.ActualValue,
		
		AnomalyScore: o.AnomalyScore,
		
		MetricValueType: o.MetricValueType,
		Alias:    (Alias)(o),
	})
}

func (o *Anomalyeventsummary) UnmarshalJSON(b []byte) error {
	var AnomalyeventsummaryMap map[string]interface{}
	err := json.Unmarshal(b, &AnomalyeventsummaryMap)
	if err != nil {
		return err
	}
	
	if MetricName, ok := AnomalyeventsummaryMap["metricName"].(string); ok {
		o.MetricName = &MetricName
	}
    
	if QueueName, ok := AnomalyeventsummaryMap["queueName"].(string); ok {
		o.QueueName = &QueueName
	}
    
	if MediaType, ok := AnomalyeventsummaryMap["mediaType"].(string); ok {
		o.MediaType = &MediaType
	}
    
	if ExpectedValue, ok := AnomalyeventsummaryMap["expectedValue"].(float64); ok {
		o.ExpectedValue = &ExpectedValue
	}
    
	if ActualValue, ok := AnomalyeventsummaryMap["actualValue"].(float64); ok {
		o.ActualValue = &ActualValue
	}
    
	if AnomalyScore, ok := AnomalyeventsummaryMap["anomalyScore"].(float64); ok {
		o.AnomalyScore = &AnomalyScore
	}
    
	if MetricValueType, ok := AnomalyeventsummaryMap["metricValueType"].(string); ok {
		o.MetricValueType = &MetricValueType
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Anomalyeventsummary) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
