package objects

import (
	"fmt"
	"slices"
)

type Choice struct {
	Value string `json:"value,omitempty"`
	Label string `json:"label,omitempty"`
}

func (c Choice) String() string {
	return c.Value
}

const (
	MaxDescriptionLength = 200
)

type NetboxObject struct {
	ID           int                    `json:"id,omitempty"`
	Tags         []*Tag                 `json:"tags,omitempty"`
	Description  string                 `json:"description,omitempty"`
	CustomFields map[string]interface{} `json:"custom_fields,omitempty"`
}

func (n NetboxObject) String() string {
	return fmt.Sprintf("ID: %d, Tags: %s, Description: %s", n.ID, n.Tags, n.Description)
}

func (n *NetboxObject) GetID() int {
	return n.ID
}

func (n *NetboxObject) GetCustomField(label string) interface{} {
	if n.CustomFields == nil {
		return nil
	}
	return n.CustomFields[label]
}

func (n *NetboxObject) SetCustomField(label string, value interface{}) {
	if n.CustomFields == nil {
		n.CustomFields = make(map[string]interface{})
	}
	n.CustomFields[label] = value
}

func (n *NetboxObject) AddTag(newTag *Tag) {
	if slices.IndexFunc(n.Tags, func(t *Tag) bool {
		return t.Name == newTag.Name
	}) == -1 {
		n.Tags = append(n.Tags, newTag)
	}
}

func (n *NetboxObject) HasTag(tag *Tag) bool {
	return slices.IndexFunc(n.Tags, func(t *Tag) bool {
		return t.Name == tag.Name
	}) >= 0
}

func (n *NetboxObject) HasTagByName(tagName string) bool {
	return slices.IndexFunc(n.Tags, func(t *Tag) bool {
		return t.Name == tagName
	}) >= 0
}

func (n *NetboxObject) RemoveTag(tag *Tag) {
	index := slices.IndexFunc(n.Tags, func(t *Tag) bool {
		return t.Name == tag.Name
	})
	if index >= 0 {
		n.Tags = append(n.Tags[:index], n.Tags[index+1:]...)
	}
}
