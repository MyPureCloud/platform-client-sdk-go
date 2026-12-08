package platformclientv2
import (
	"time"
	"github.com/leekchan/timeutil"
	"reflect"
	"encoding/json"
	"strconv"
	"strings"
)

// Relationshipsexport
type Relationshipsexport struct { 
	// SetFieldNames defines the list of fields to use for controlled JSON serialization
	SetFieldNames map[string]bool `json:"-"`
	// Id - The globally unique identifier for the object.
	Id *string `json:"id,omitempty"`

	// DivisionIds - Division IDs of entities. If omitted or empty on create, the caller's divisions are used. In responses, an empty list means all divisions. * means the Unassigned division
	DivisionIds *[]string `json:"divisionIds,omitempty"`

	// CreatedBy - The user that created this request
	CreatedBy *Domainentityref `json:"createdBy,omitempty"`

	// DateCreated - When the request was submitted. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateCreated *time.Time `json:"dateCreated,omitempty"`

	// DateCompletion - When the request reached a terminal state. Date time is represented as an ISO-8601 string. For example: yyyy-MM-ddTHH:mm:ss[.mmm]Z
	DateCompletion *time.Time `json:"dateCompletion,omitempty"`

	// Status - The status of the request
	Status *string `json:"status,omitempty"`

	// DownloadUrl - The location where the results of the request can be retrieved
	DownloadUrl *string `json:"downloadUrl,omitempty"`

	// ResultRowCount - Number of rows returned by the export query
	ResultRowCount *int `json:"resultRowCount,omitempty"`

	// QueryConditions - Query conditions to apply on export
	QueryConditions *Relationshipsexportqueryconditions `json:"queryConditions,omitempty"`

	// SelfUri - The URI for this object
	SelfUri *string `json:"selfUri,omitempty"`
}

// SetField uses reflection to set a field on the model if the model has a property SetFieldNames, and triggers custom JSON serialization logic to only serialize properties that have been set using this function.
func (o *Relationshipsexport) SetField(field string, fieldValue interface{}) {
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

func (o Relationshipsexport) MarshalJSON() ([]byte, error) {
	// Special processing to dynamically construct object using only field names that have been set using SetField. This generates payloads suitable for use with PATCH API endpoints.
	if len(o.SetFieldNames) > 0 {
		// Get reflection Value
		val := reflect.ValueOf(o)

		// Known field names that require type overrides
		dateTimeFields := []string{ "DateCreated","DateCompletion", }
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
	type Alias Relationshipsexport
	
	DateCreated := new(string)
	if o.DateCreated != nil {
		
		*DateCreated = timeutil.Strftime(o.DateCreated, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateCreated = nil
	}
	
	DateCompletion := new(string)
	if o.DateCompletion != nil {
		
		*DateCompletion = timeutil.Strftime(o.DateCompletion, "%Y-%m-%dT%H:%M:%S.%fZ")
	} else {
		DateCompletion = nil
	}
	
	return json.Marshal(&struct { 
		Id *string `json:"id,omitempty"`
		
		DivisionIds *[]string `json:"divisionIds,omitempty"`
		
		CreatedBy *Domainentityref `json:"createdBy,omitempty"`
		
		DateCreated *string `json:"dateCreated,omitempty"`
		
		DateCompletion *string `json:"dateCompletion,omitempty"`
		
		Status *string `json:"status,omitempty"`
		
		DownloadUrl *string `json:"downloadUrl,omitempty"`
		
		ResultRowCount *int `json:"resultRowCount,omitempty"`
		
		QueryConditions *Relationshipsexportqueryconditions `json:"queryConditions,omitempty"`
		
		SelfUri *string `json:"selfUri,omitempty"`
		Alias
	}{ 
		Id: o.Id,
		
		DivisionIds: o.DivisionIds,
		
		CreatedBy: o.CreatedBy,
		
		DateCreated: DateCreated,
		
		DateCompletion: DateCompletion,
		
		Status: o.Status,
		
		DownloadUrl: o.DownloadUrl,
		
		ResultRowCount: o.ResultRowCount,
		
		QueryConditions: o.QueryConditions,
		
		SelfUri: o.SelfUri,
		Alias:    (Alias)(o),
	})
}

func (o *Relationshipsexport) UnmarshalJSON(b []byte) error {
	var RelationshipsexportMap map[string]interface{}
	err := json.Unmarshal(b, &RelationshipsexportMap)
	if err != nil {
		return err
	}
	
	if Id, ok := RelationshipsexportMap["id"].(string); ok {
		o.Id = &Id
	}
    
	if DivisionIds, ok := RelationshipsexportMap["divisionIds"].([]interface{}); ok {
		DivisionIdsString, _ := json.Marshal(DivisionIds)
		json.Unmarshal(DivisionIdsString, &o.DivisionIds)
	}
	
	if CreatedBy, ok := RelationshipsexportMap["createdBy"].(map[string]interface{}); ok {
		CreatedByString, _ := json.Marshal(CreatedBy)
		json.Unmarshal(CreatedByString, &o.CreatedBy)
	}
	
	if dateCreatedString, ok := RelationshipsexportMap["dateCreated"].(string); ok {
		DateCreated, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateCreatedString)
		o.DateCreated = &DateCreated
	}
	
	if dateCompletionString, ok := RelationshipsexportMap["dateCompletion"].(string); ok {
		DateCompletion, _ := time.Parse("2006-01-02T15:04:05.999999Z", dateCompletionString)
		o.DateCompletion = &DateCompletion
	}
	
	if Status, ok := RelationshipsexportMap["status"].(string); ok {
		o.Status = &Status
	}
    
	if DownloadUrl, ok := RelationshipsexportMap["downloadUrl"].(string); ok {
		o.DownloadUrl = &DownloadUrl
	}
    
	if ResultRowCount, ok := RelationshipsexportMap["resultRowCount"].(float64); ok {
		ResultRowCountInt := int(ResultRowCount)
		o.ResultRowCount = &ResultRowCountInt
	}
	
	if QueryConditions, ok := RelationshipsexportMap["queryConditions"].(map[string]interface{}); ok {
		QueryConditionsString, _ := json.Marshal(QueryConditions)
		json.Unmarshal(QueryConditionsString, &o.QueryConditions)
	}
	
	if SelfUri, ok := RelationshipsexportMap["selfUri"].(string); ok {
		o.SelfUri = &SelfUri
	}
    

	return nil
}

// String returns a JSON representation of the model
func (o *Relationshipsexport) String() string {
	j, _ := json.Marshal(o)
	str, _ := strconv.Unquote(strings.Replace(strconv.Quote(string(j)), `\\u`, `\u`, -1))

	return str
}
