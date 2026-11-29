package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type Tag struct {
	ID          int             `json:"id,omitempty"`
	Name        string          `json:"name,omitempty"`
	Slug        string          `json:"slug,omitempty"`
	Color       constants.Color `json:"color,omitempty"`
	Description string          `json:"description,omitempty"`
}

func (t Tag) String() string {
	return fmt.Sprintf("Tag{Name: %s}", t.Name)
}

func (t *Tag) GetID() int {
	return t.ID
}
func (t *Tag) GetObjectType() constants.ContentType {
	return constants.ContentTypeExtrasTag
}

func (t *Tag) GetAPIPath() constants.APIPath {
	return constants.TagsAPIPath
}

type CustomFieldType struct {
	Choice
}

var (
	CustomFieldTypeText     = CustomFieldType{Choice{Value: "text", Label: "Text"}}
	CustomFieldTypeLongText = CustomFieldType{Choice{Value: "longtext", Label: "Text (long)"}}
	CustomFieldTypeInteger  = CustomFieldType{Choice{Value: "integer", Label: "Integer"}}
	CustomFieldTypeDecimal  = CustomFieldType{Choice{Value: "decimal", Label: "Decimal"}}
	CustomFieldTypeBoolean  = CustomFieldType{
		Choice{Value: "boolean", Label: "Boolean (true/false)"},
	}
	CustomFieldTypeDate = CustomFieldType{Choice{Value: "date", Label: "Date"}}
)

type FilterLogic struct {
	Choice
}

var (
	FilterLogicLoose = FilterLogic{Choice{Value: "loose", Label: "Loose"}}
)

type CustomFieldUIVisible struct {
	Choice
}

var (
	CustomFieldUIVisibleAlways = CustomFieldUIVisible{Choice{Value: "always", Label: "Always"}}
	CustomFieldUIVisibleIfSet  = CustomFieldUIVisible{Choice{Value: "if-set", Label: "If set"}}
	CustomFieldUIVisibleHidden = CustomFieldUIVisible{Choice{Value: "hidden", Label: "Hidden"}}
)

type CustomFieldUIEditable struct {
	Choice
}

var (
	CustomFieldUIEditableYes    = CustomFieldUIEditable{Choice{Value: "yes", Label: "Yes"}}
	CustomFieldUIEditableNo     = CustomFieldUIEditable{Choice{Value: "no", Label: "No"}}
	CustomFieldUIEditableHidden = CustomFieldUIEditable{Choice{Value: "hidden", Label: "Hidden"}}
)

const (
	DisplayWeightDefault = 100
	SearchWeightDefault  = 1000
)

type CustomField struct {
	ID                    int                     `json:"id,omitempty"`
	Name                  string                  `json:"name,omitempty"`
	Label                 string                  `json:"label,omitempty"`
	Type                  CustomFieldType         `json:"type,omitempty"`
	ObjectTypes           []constants.ContentType `json:"object_types,omitempty"`
	Description           string                  `json:"description,omitempty"`
	SearchWeight          int                     `json:"search_weight,omitempty"`
	FilterLogic           FilterLogic             `json:"filter_logic,omitempty"`
	CustomFieldUIVisible  *CustomFieldUIVisible   `json:"ui_visible,omitempty"`
	CustomFieldUIEditable *CustomFieldUIEditable  `json:"ui_editable,omitempty"`
	DisplayWeight         int                     `json:"weight,omitempty"`
	Default               interface{}             `json:"default"`
	Required              bool                    `json:"required"`
}

func (cf CustomField) String() string {
	return fmt.Sprintf("CustomField{ID: %d, Name: %s}", cf.ID, cf.Name)
}

func (cf *CustomField) GetID() int {
	return cf.ID
}
func (cf *CustomField) GetObjectType() constants.ContentType {
	return constants.ContentTypeExtrasCustomField
}
func (cf *CustomField) GetAPIPath() constants.APIPath {
	return constants.CustomFieldsAPIPath
}
