package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Effortscoreresponse - Effort score data
type Effortscoreresponse struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// EffortScore - Average effort score for the filtered window
	EffortScore *int `json:"effortScore,omitempty"`

	// Change - Comparison of the current effort score against the prior window
	Change *Effortscorechange `json:"change,omitempty"`

	// ConversationCount - Conversation count after filters are applied
	ConversationCount *int `json:"conversationCount,omitempty"`

	// CustomerCount - Distinct customer count after filters are applied
	CustomerCount *int `json:"customerCount,omitempty"`

	// CustomerBandRatio - Percentage (0-100) of customers in the filtered band relative to all customers for the time range
	CustomerBandRatio *float64 `json:"customerBandRatio,omitempty"`

	// Bands - Effort score band cutoffs for the org
	Bands *Effortscorebands `json:"bands,omitempty"`

	// Trends - Per-day effort score trends for the filtered window
	Trends *Effortscoretrends `json:"trends,omitempty"`

	// Contributors - Effort driver contribution percentages that sum to 100
	Contributors *Effortscorecontributors `json:"contributors,omitempty"`

	// DateWindowStart - Inclusive start date of the filtered window. Dates are represented as an ISO-8601 string. For example: yyyy-MM-dd
	DateWindowStart *time.Time `json:"dateWindowStart,omitempty"`

	// DateWindowEnd - Inclusive end date of the filtered window. Dates are represented as an ISO-8601 string. For example: yyyy-MM-dd
	DateWindowEnd *time.Time `json:"dateWindowEnd,omitempty"`

	// TopFlowsByConversation - Top flows for the filtered window ranked by distinct conversations
	TopFlowsByConversation *Effortscoretopflows `json:"topFlowsByConversation,omitempty"`

	// TopFlowsByCustomer - Top flows for the filtered window ranked by distinct customers
	TopFlowsByCustomer *Effortscoretopflows `json:"topFlowsByCustomer,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Effortscoreresponse) SetField(field string, fieldValue interface{}) {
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

func (o Effortscoreresponse) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{  }
		localDateTimeFields := []string{  }
		dateFields := []string{ "DateWindowStart","DateWindowEnd", }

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
	type Alias Effortscoreresponse
	
	DateWindowStart := new(string)
	if o.DateWindowStart != nil {
		*DateWindowStart = timeutil.Strftime(o.DateWindowStart, "%Y-%m-%d")
	} else {
		DateWindowStart = nil
	}
	
	DateWindowEnd := new(string)
	if o.DateWindowEnd != nil {
		*DateWindowEnd = timeutil.Strftime(o.DateWindowEnd, "%Y-%m-%d")
	} else {
		DateWindowEnd = nil
	}
	
	return json.Marshal(&struct { 
		EffortScore *int `json:"effortScore,omitempty"`
		
		Change *Effortscorechange `json:"change,omitempty"`
		
		ConversationCount *int `json:"conversationCount,omitempty"`
		
		CustomerCount *int `json:"customerCount,omitempty"`
		
		CustomerBandRatio *float64 `json:"customerBandRatio,omitempty"`
		
		Bands *Effortscorebands `json:"bands,omitempty"`
		
		Trends *Effortscoretrends `json:"trends,omitempty"`
		
		Contributors *Effortscorecontributors `json:"contributors,omitempty"`
		
		DateWindowStart *string `json:"dateWindowStart,omitempty"`
		
		DateWindowEnd *string `json:"dateWindowEnd,omitempty"`
		
		TopFlowsByConversation *Effortscoretopflows `json:"topFlowsByConversation,omitempty"`
		
		TopFlowsByCustomer *Effortscoretopflows `json:"topFlowsByCustomer,omitempty"`
		Alias
	}{ 
		EffortScore: o.EffortScore,
		
		Change: o.Change,
		
		ConversationCount: o.ConversationCount,
		
		CustomerCount: o.CustomerCount,
		
		CustomerBandRatio: o.CustomerBandRatio,
		
		Bands: o.Bands,
		
		Trends: o.Trends,
		
		Contributors: o.Contributors,
		
		DateWindowStart: DateWindowStart,
		
		DateWindowEnd: DateWindowEnd,
		
		TopFlowsByConversation: o.TopFlowsByConversation,
		
		TopFlowsByCustomer: o.TopFlowsByCustomer,
		Alias:    (Alias)(o),
	})
}

func (o *Effortscoreresponse) UnmarshalJSON(b []byte) error {
	var EffortscoreresponseMap map[string]interface{}
	err := json.Unmarshal(b, &EffortscoreresponseMap)
	if err != nil {
		return err
	}
	
	if EffortScore, ok := EffortscoreresponseMap["effortScore"].(float64); ok {
		EffortScoreInt := int(EffortScore)
		o.EffortScore = &EffortScoreInt
	}
	
	if Change, ok := EffortscoreresponseMap["change"].(map[string]interface{}); ok {
		ChangeString, _ := json.Marshal(Change)
		json.Unmarshal(ChangeString, &o.Change)
	}
	
	if ConversationCount, ok := EffortscoreresponseMap["conversationCount"].(float64); ok {
		ConversationCountInt := int(ConversationCount)
		o.ConversationCount = &ConversationCountInt
	}
	
	if CustomerCount, ok := EffortscoreresponseMap["customerCount"].(float64); ok {
		CustomerCountInt := int(CustomerCount)
		o.CustomerCount = &CustomerCountInt
	}
	
	if CustomerBandRatio, ok := EffortscoreresponseMap["customerBandRatio"].(float64); ok {
		o.CustomerBandRatio = &CustomerBandRatio
	}
    
	if Bands, ok := EffortscoreresponseMap["bands"].(map[string]interface{}); ok {
		BandsString, _ := json.Marshal(Bands)
		json.Unmarshal(BandsString, &o.Bands)
	}
	
	if Trends, ok := EffortscoreresponseMap["trends"].(map[string]interface{}); ok {
		TrendsString, _ := json.Marshal(Trends)
		json.Unmarshal(TrendsString, &o.Trends)
	}
	
	if Contributors, ok := EffortscoreresponseMap["contributors"].(map[string]interface{}); ok {
		ContributorsString, _ := json.Marshal(Contributors)
		json.Unmarshal(ContributorsString, &o.Contributors)
	}
	
	if dateWindowStartString, ok := EffortscoreresponseMap["dateWindowStart"].(string); ok {
		DateWindowStart, _ := time.Parse("2006-01-02", dateWindowStartString)
		o.DateWindowStart = &DateWindowStart
	}
	
	if dateWindowEndString, ok := EffortscoreresponseMap["dateWindowEnd"].(string); ok {
		DateWindowEnd, _ := time.Parse("2006-01-02", dateWindowEndString)
		o.DateWindowEnd = &DateWindowEnd
	}
	
	if TopFlowsByConversation, ok := EffortscoreresponseMap["topFlowsByConversation"].(map[string]interface{}); ok {
		TopFlowsByConversationString, _ := json.Marshal(TopFlowsByConversation)
		json.Unmarshal(TopFlowsByConversationString, &o.TopFlowsByConversation)
	}
	
	if TopFlowsByCustomer, ok := EffortscoreresponseMap["topFlowsByCustomer"].(map[string]interface{}); ok {
		TopFlowsByCustomerString, _ := json.Marshal(TopFlowsByCustomer)
		json.Unmarshal(TopFlowsByCustomerString, &o.TopFlowsByCustomer)
	}
	

	return nil
}

// String returns a JSON representation of the model
func (o *Effortscoreresponse) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
