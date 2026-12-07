package platformclientv2
import (
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Sentimentitem
type Sentimentitem struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// TranscriptId - The ID of the transcript the phrase belongs to
	TranscriptId *string `json:"transcriptId,omitempty"`

	// Duration - The duration of the phrase
	Duration *Sentimentitemduration `json:"duration,omitempty"`

	// Score - The sentiment score of the phrase
	Score *float64 `json:"score,omitempty"`

	// Phrase - The phrase text
	Phrase *string `json:"phrase,omitempty"`

	// StartTimeMs - The start time of the phrase in milliseconds
	StartTimeMs *int `json:"startTimeMs,omitempty"`

	// Offset - The offset of the phrase within the transcript
	Offset *Sentimentitemoffset `json:"offset,omitempty"`

	// VarType - The part of the email the phrase belongs to. Only set for email interactions, null otherwise
	VarType *string `json:"type,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Sentimentitem) SetField(field string, fieldValue interface{}) {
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

func (o Sentimentitem) MarshalJSON() ([]byte, error) {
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
	type Alias Sentimentitem
	
	return json.Marshal(&struct { 
		TranscriptId *string `json:"transcriptId,omitempty"`
		
		Duration *Sentimentitemduration `json:"duration,omitempty"`
		
		Score *float64 `json:"score,omitempty"`
		
		Phrase *string `json:"phrase,omitempty"`
		
		StartTimeMs *int `json:"startTimeMs,omitempty"`
		
		Offset *Sentimentitemoffset `json:"offset,omitempty"`
		
		VarType *string `json:"type,omitempty"`
		Alias
	}{ 
		TranscriptId: o.TranscriptId,
		
		Duration: o.Duration,
		
		Score: o.Score,
		
		Phrase: o.Phrase,
		
		StartTimeMs: o.StartTimeMs,
		
		Offset: o.Offset,
		
		VarType: o.VarType,
		Alias:    (Alias)(o),
	})
}

func (o *Sentimentitem) UnmarshalJSON(b []byte) error {
	var SentimentitemMap map[string]interface{}
	err := json.Unmarshal(b, &SentimentitemMap)
	if err != nil {
		return err
	}
	
	if TranscriptId, ok := SentimentitemMap["transcriptId"].(string); ok {
		o.TranscriptId = &TranscriptId
	}
    
	if Duration, ok := SentimentitemMap["duration"].(map[string]interface{}); ok {
		DurationString, _ := json.Marshal(Duration)
		json.Unmarshal(DurationString, &o.Duration)
	}
	
	if Score, ok := SentimentitemMap["score"].(float64); ok {
		o.Score = &Score
	}
    
	if Phrase, ok := SentimentitemMap["phrase"].(string); ok {
		o.Phrase = &Phrase
	}
    
	if StartTimeMs, ok := SentimentitemMap["startTimeMs"].(float64); ok {
		StartTimeMsInt := int(StartTimeMs)
		o.StartTimeMs = &StartTimeMsInt
	}
	
	if Offset, ok := SentimentitemMap["offset"].(map[string]interface{}); ok {
		OffsetString, _ := json.Marshal(Offset)
		json.Unmarshal(OffsetString, &o.Offset)
	}
	
	if VarType, ok := SentimentitemMap["type"].(string); ok {
		o.VarType = &VarType
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Sentimentitem) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
