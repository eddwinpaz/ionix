package domain

import "testing"

func TestAssignableByAdmin(t *testing.T) {
	tests := []struct {
		role Role
		want bool
	}{
		{RoleEjecutor, true},
		{RoleAuditor, true},
		{RoleAdmin, false},
		{"otro", false},
	}

	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			if got := AssignableByAdmin(tt.role); got != tt.want {
				t.Errorf("AssignableByAdmin(%s) = %v, se esperaba %v", tt.role, got, tt.want)
			}
		})
	}
}
