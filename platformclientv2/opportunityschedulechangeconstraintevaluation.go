package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Opportunityschedulechangeconstraintevaluation
type Opportunityschedulechangeconstraintevaluation struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// EvaluationState - Whether the rule was applied. Evaluated means a rule applied and has an outcome. Missing means the business unit mode is on but no rule is configured for the agent's work plan, so there is no outcome and the missing association behavior applies
	EvaluationState *string `json:"evaluationState,omitempty"`

	// MissingAssociationBehavior - How the business unit handles an agent whose work plan has no rule. Present only when the evaluation state is Missing
	MissingAssociationBehavior *string `json:"missingAssociationBehavior,omitempty"`

	// Outcome - The result of the evaluation. Present only when the evaluation state is Evaluated
	Outcome *string `json:"outcome,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Opportunityschedulechangeconstraintevaluation) SetField(field string, fieldValue interface{}) {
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

func (o Opportunityschedulechangeconstraintevaluation) MarshalJSON() ([]byte, error) {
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
	type Alias Opportunityschedulechangeconstraintevaluation
	
	return json.Marshal(&struct { 
		EvaluationState *string `json:"evaluationState,omitempty"`
		
		MissingAssociationBehavior *string `json:"missingAssociationBehavior,omitempty"`
		
		Outcome *string `json:"outcome,omitempty"`
		Alias
	}{ 
		EvaluationState: o.EvaluationState,
		
		MissingAssociationBehavior: o.MissingAssociationBehavior,
		
		Outcome: o.Outcome,
		Alias:    (Alias)(o),
	})
}

func (o *Opportunityschedulechangeconstraintevaluation) UnmarshalJSON(b []byte) error {
	var OpportunityschedulechangeconstraintevaluationMap map[string]interface{}
	err := json.Unmarshal(b, &OpportunityschedulechangeconstraintevaluationMap)
	if err != nil {
		return err
	}
	
	if EvaluationState, ok := OpportunityschedulechangeconstraintevaluationMap["evaluationState"].(string); ok {
		o.EvaluationState = &EvaluationState
	}
    
	if MissingAssociationBehavior, ok := OpportunityschedulechangeconstraintevaluationMap["missingAssociationBehavior"].(string); ok {
		o.MissingAssociationBehavior = &MissingAssociationBehavior
	}
    
	if Outcome, ok := OpportunityschedulechangeconstraintevaluationMap["outcome"].(string); ok {
		o.Outcome = &Outcome
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Opportunityschedulechangeconstraintevaluation) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
