Package main

import "testing"

func TestDefaultTasks(t *testing.T) {
	c := defaultTasks()

	if len(c) != 3 {
		t.Errorf("The expected amount of chores is 3, that is not reflecting. Pleae check script.")
	}
	
	if len(c) > 3 {
		t.Errorf("This should be ")
	}
}
