package sky

import "testing"

func TestEveryConditionHasANameThatParsesBack(t *testing.T) {
	for _, condition := range All() {
		parsed, err := Parse(condition.String())
		if err != nil || parsed != condition {
			t.Errorf("Parse(%q) = %v, %v", condition.String(), parsed, err)
		}
	}
	if _, err := Parse("sunny"); err == nil {
		t.Error("Parse accepted a name that is not a condition")
	}
}
