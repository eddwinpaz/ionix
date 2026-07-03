package domain

// Role representa el perfil de un usuario.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleEjecutor Role = "ejecutor"
	RoleAuditor  Role = "auditor"
)

// ValidRole indica si el valor corresponde a un perfil conocido.
func ValidRole(r Role) bool {
	switch r {
	case RoleAdmin, RoleEjecutor, RoleAuditor:
		return true
	default:
		return false
	}
}

// AssignableByAdmin indica si un administrador puede asignar este rol al crear
// o editar un usuario. El enunciado prohíbe crear nuevos administradores.
func AssignableByAdmin(r Role) bool {
	return r == RoleEjecutor || r == RoleAuditor
}
