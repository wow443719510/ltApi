package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(pw string) (string, error) {
    b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
    if err != nil { return "", err }
    return string(b), nil
}

func CheckPassword(hashed string, plain string) bool {
    if hashed == "" { return false }
    return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}

