package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Emailsummarysetting
type Emailsummarysetting struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The globally unique identifier for the object.
	Id *string `json:"id,omitempty"`

	// Name - Name of the summary setting.
	Name *string `json:"name,omitempty"`

	// DateModified - The date and time the setting was last modified. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateModified *time.Time `json:"dateModified,omitempty"`

	// InteractionType - The interaction type the setting can be used for
	InteractionType *string `json:"interactionType,omitempty"`

	// Language - Language of the generated summary, e.g. en-US, it-IT.
	Language *string `json:"language,omitempty"`

	// SummaryType - Level of detail of the generated summary.
	SummaryType *string `json:"summaryType,omitempty"`

	// Format - Format of the generated summary.
	Format *string `json:"format,omitempty"`

	// MaskPII - Displaying PII in the generated summary.
	MaskPII *Summarysettingpii `json:"maskPII,omitempty"`

	// DateCreated - The date and time the setting was created. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateCreated *time.Time `json:"dateCreated,omitempty"`

	// PredefinedInsights - Set which insights to include in the generated summary by default.
	PredefinedInsights *[]string `json:"predefinedInsights,omitempty"`

	// CustomLabels - Custom label definition.
	CustomLabels *[]Emailsummarycustomlabel `json:"customLabels,omitempty"`

	// ParticipantLabels - How to refer to interaction participants in the generated summary.
	ParticipantLabels *Emailsummarysettingparticipantlabels `json:"participantLabels,omitempty"`

	// SelfUri - The URI for this object
	SelfUri *string `json:"selfUri,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Emailsummarysetting) SetField(field string, fieldValue interface{}) {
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

func (o Emailsummarysetting) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{ "DateModified","DateCreated", }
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
	type Alias Emailsummarysetting
	
	DateModified := new(string)
	if o.DateModified != nil {
		
		*DateModified = timeutil.Strftime(o.DateModified, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateModified = nil
	}
	
	DateCreated := new(string)
	if o.DateCreated != nil {
		
		*DateCreated = timeutil.Strftime(o.DateCreated, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateCreated = nil
	}
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		Name *string `json:"name,omitempty"`
		
		DateModified *string `json:"dateModified,omitempty"`
		
		InteractionType *string `json:"interactionType,omitempty"`
		
		Language *string `json:"language,omitempty"`
		
		SummaryType *string `json:"summaryType,omitempty"`
		
		Format *string `json:"format,omitempty"`
		
		MaskPII *Summarysettingpii `json:"maskPII,omitempty"`
		
		DateCreated *string `json:"dateCreated,omitempty"`
		
		PredefinedInsights *[]string `json:"predefinedInsights,omitempty"`
		
		CustomLabels *[]Emailsummarycustomlabel `json:"customLabels,omitempty"`
		
		ParticipantLabels *Emailsummarysettingparticipantlabels `json:"participantLabels,omitempty"`
		
		SelfUri *string `json:"selfUri,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		Name: o.Name,
		
		DateModified: DateModified,
		
		InteractionType: o.InteractionType,
		
		Language: o.Language,
		
		SummaryType: o.SummaryType,
		
		Format: o.Format,
		
		MaskPII: o.MaskPII,
		
		DateCreated: DateCreated,
		
		PredefinedInsights: o.PredefinedInsights,
		
		CustomLabels: o.CustomLabels,
		
		ParticipantLabels: o.ParticipantLabels,
		
		SelfUri: o.SelfUri,
		Alias:    (Alias)(o),
	})
}

func (o *Emailsummarysetting) UnmarshalJSON(b []byte) error {
	var EmailsummarysettingMap map[string]interface{}
	err := json.Unmarshal(b, &EmailsummarysettingMap)
	if err != nil {
		return err
	}
	
	if Id, ok := EmailsummarysettingMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if Name, ok := EmailsummarysettingMap["name"].(string); ok {
		o.Name = &Name
	}
    
	if dateModifiedString, ok := EmailsummarysettingMap["dateModified"].(string); ok {
		DateModified, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateModifiedString)
		o.DateModified = &DateModified
	}
	
	if InteractionType, ok := EmailsummarysettingMap["interactionType"].(string); ok {
		o.InteractionType = &InteractionType
	}
    
	if Language, ok := EmailsummarysettingMap["language"].(string); ok {
		o.Language = &Language
	}
    
	if SummaryType, ok := EmailsummarysettingMap["summaryType"].(string); ok {
		o.SummaryType = &SummaryType
	}
    
	if Format, ok := EmailsummarysettingMap["format"].(string); ok {
		o.Format = &Format
	}
    
	if MaskPII, ok := EmailsummarysettingMap["maskPII"].(map[string]interface{}); ok {
		MaskPIIString, _ := json.Marshal(MaskPII)
		json.Unmarshal(MaskPIIString, &o.MaskPII)
	}
	
	if dateCreatedString, ok := EmailsummarysettingMap["dateCreated"].(string); ok {
		DateCreated, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateCreatedString)
		o.DateCreated = &DateCreated
	}
	
	if PredefinedInsights, ok := EmailsummarysettingMap["predefinedInsights"].([]interface{}); ok {
		PredefinedInsightsString, _ := json.Marshal(PredefinedInsights)
		json.Unmarshal(PredefinedInsightsString, &o.PredefinedInsights)
	}
	
	if CustomLabels, ok := EmailsummarysettingMap["customLabels"].([]interface{}); ok {
		CustomLabelsString, _ := json.Marshal(CustomLabels)
		json.Unmarshal(CustomLabelsString, &o.CustomLabels)
	}
	
	if ParticipantLabels, ok := EmailsummarysettingMap["participantLabels"].(map[string]interface{}); ok {
		ParticipantLabelsString, _ := json.Marshal(ParticipantLabels)
		json.Unmarshal(ParticipantLabelsString, &o.ParticipantLabels)
	}
	
	if SelfUri, ok := EmailsummarysettingMap["selfUri"].(string); ok {
		o.SelfUri = &SelfUri
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Emailsummarysetting) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
