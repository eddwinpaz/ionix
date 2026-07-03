package auth

import "golang.org/x/crypto/bcrypt"

// dummyHash es un hash bcrypt fijo usado para gastar tiempo comparable cuando
// el usuario no existe, evitando revelar por tiempo si un email está registrado.
const dummyHash = "$2a$10$CejvYSqDwNQO6hH1OjXpDuMkc2vtY4N.1ng0ioZYaa60Uq/65z8wq"

// HashPassword genera el hash bcrypt de una contraseña en texto plano.
func HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword compara una contraseña en texto plano contra su hash.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// DummyCompare realiza una comparación bcrypt descartable para igualar el costo
// temporal del login cuando el usuario no existe.
func DummyCompare(plain string) {
	_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(plain))
}
