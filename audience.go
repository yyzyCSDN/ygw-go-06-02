package rollout

import "strings"

type User struct {
	ID         string            `json:"id"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type Operator string

const (
	OperatorEquals Operator = "equals"
	OperatorOneOf  Operator = "one_of"
	OperatorPrefix Operator = "prefix"
)

type Condition struct {
	Attribute string   `json:"attribute"`
	Operator  Operator `json:"operator"`
	Values    []string `json:"values"`
}

type Segment struct {
	Key        string      `json:"key"`
	MatchAll   bool        `json:"match_all"`
	Conditions []Condition `json:"conditions"`
}

func (s Segment) Clone() Segment {
	s.Conditions = append([]Condition(nil), s.Conditions...)
	for i := range s.Conditions {
		s.Conditions[i].Values = append([]string(nil), s.Conditions[i].Values...)
	}
	return s
}

func (s Segment) Matches(user User) bool {
	if len(s.Conditions) == 0 {
		return false
	}
	matched := 0
	for _, condition := range s.Conditions {
		actual := user.Attributes[condition.Attribute]
		if condition.matches(actual) {
			matched++
		} else if s.MatchAll {
			return false
		}
	}
	if s.MatchAll {
		return matched == len(s.Conditions)
	}
	return matched > 0
}

func (c Condition) matches(actual string) bool {
	switch c.Operator {
	case OperatorEquals:
		return len(c.Values) == 1 && actual == c.Values[0]
	case OperatorOneOf:
		for _, value := range c.Values {
			if actual == value {
				return true
			}
		}
	case OperatorPrefix:
		return len(c.Values) == 1 && strings.HasPrefix(actual, c.Values[0])
	}
	return false
}
