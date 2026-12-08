package cli

import (
	"fmt"
	"strings"
)

const choiceAuto = "auto"

type choiceOption struct {
	name     string
	apiValue string
}

type choice struct {
	selected string
	options  []choiceOption
}

func newChoice(defaultName string, options ...choiceOption) *choice {
	return &choice{selected: defaultName, options: options}
}

func (c *choice) String() string {
	return c.selected
}

func (c *choice) Type() string {
	return "string"
}

func (c *choice) Set(value string) error {
	for _, option := range c.options {
		if option.name == value {
			c.selected = value
			return nil
		}
	}
	return fmt.Errorf("must be one of %s", c.names())
}

func (c *choice) names() string {
	names := make([]string, 0, len(c.options))
	for _, option := range c.options {
		names = append(names, option.name)
	}
	return strings.Join(names, ", ")
}

// apiValue returns nil for auto, leaving detection to the server.
func (c *choice) apiValue() *string {
	for _, option := range c.options {
		if option.name == c.selected && option.apiValue != "" {
			return new(option.apiValue)
		}
	}
	return nil
}

func (c *choice) usage(subject string) string {
	return subject + ": " + c.names()
}
