package service

import (
	"strings"
	"testing"

	"github.com/aatapu/orderbill_backend/internal/config"
	"golang.org/x/crypto/bcrypt"
)

func TestUserServicePasswordHandling(t *testing.T) {
	// Create a new UserService instance
	cfg := &config.Config{}
	userService := NewUserService(nil, cfg)

	// Test password hashing
	testPassword := "testPassword123"
	hashedPassword, err := userService.hashPassword(testPassword)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	t.Logf("Original password: %s", testPassword)
	t.Logf("Hashed password: %s", hashedPassword)
	t.Logf("Hash hex: %x", []byte(hashedPassword))

	// Verify hash format
	if !strings.HasPrefix(hashedPassword, "$2a$") && !strings.HasPrefix(hashedPassword, "$2b$") {
		t.Error("Invalid hash format")
	}

	// Test password comparison with correct password
	err = userService.comparePasswords(hashedPassword, testPassword)
	if err != nil {
		t.Errorf("Password comparison failed with correct password: %v", err)
	}

	// Test password comparison with incorrect password
	err = userService.comparePasswords(hashedPassword, "wrongPassword")
	if err == nil {
		t.Error("Password comparison should fail with incorrect password")
	}

	// Test password comparison with empty password
	err = userService.comparePasswords(hashedPassword, "")
	if err == nil {
		t.Error("Password comparison should fail with empty password")
	}

	// Test password comparison with whitespace-padded password
	err = userService.comparePasswords(hashedPassword, "  "+testPassword+"  ")
	if err != nil {
		t.Errorf("Password comparison failed with whitespace-padded password: %v", err)
	}
}

func TestPasswordHashing(t *testing.T) {
	password := "test123"
	storedHash := "$2a$10$/0t5VpjsXF5AtPc3.Ixf2eWRU5it3Xe161FdwYxjWGdZFfCt9f306"

	t.Logf("Testing with password: %s", password)
	t.Logf("Testing with stored hash: %s", storedHash)
	t.Logf("Password bytes: %v", []byte(password))
	t.Logf("Hash bytes: %v", []byte(storedHash))

	// Test direct comparison with stored hash
	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err != nil {
		t.Errorf("Password comparison with stored hash failed: %v", err)
		t.Logf("Password bytes length: %d", len([]byte(password)))
		t.Logf("Hash bytes length: %d", len([]byte(storedHash)))
		t.Logf("Password hex: %x", []byte(password))
		t.Logf("Hash hex: %x", []byte(storedHash))
	} else {
		t.Log("Password comparison with stored hash succeeded")
	}

	// Generate a new hash and verify it
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}
	t.Logf("Generated new hash: %s", string(hashedPassword))

	// Compare with the newly generated hash
	err = bcrypt.CompareHashAndPassword(hashedPassword, []byte(password))
	if err != nil {
		t.Errorf("Password comparison with new hash failed: %v", err)
		t.Logf("Password hex: %x", []byte(password))
		t.Logf("Hash hex: %x", hashedPassword)
	} else {
		t.Log("Password comparison with new hash succeeded")
	}

	// Test with incorrect password
	wrongPassword := "wrongpassword"
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(wrongPassword))
	if err == nil {
		t.Error("Expected error with wrong password, but got none")
	} else {
		t.Logf("Got expected error with wrong password: %v", err)
	}

	// Test with empty password
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(""))
	if err == nil {
		t.Error("Expected error with empty password, but got none")
	} else {
		t.Logf("Got expected error with empty password: %v", err)
	}

	// Test with whitespace-padded password
	paddedPassword := "  test123  "
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(paddedPassword))
	if err == nil {
		t.Error("Expected error with whitespace-padded password, but got none")
	} else {
		t.Logf("Got expected error with whitespace-padded password: %v", err)
	}

	// Test with trimmed padded password
	trimmedPassword := strings.TrimSpace(paddedPassword)
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(trimmedPassword))
	if err != nil {
		t.Errorf("Password comparison with trimmed password failed: %v", err)
		t.Logf("Trimmed password hex: %x", []byte(trimmedPassword))
	} else {
		t.Log("Password comparison with trimmed password succeeded")
	}

	// Test with raw bytes comparison
	rawPassword := []byte(password)
	rawHash := []byte(hashedPassword)
	err = bcrypt.CompareHashAndPassword(rawHash, rawPassword)
	if err != nil {
		t.Errorf("Password comparison with raw bytes failed: %v", err)
		t.Logf("Raw password hex: %x", rawPassword)
		t.Logf("Raw hash hex: %x", rawHash)
	} else {
		t.Log("Password comparison with raw bytes succeeded")
	}

	// Test with normalized password
	normalizedPassword := strings.TrimSpace(password)
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(normalizedPassword))
	if err != nil {
		t.Errorf("Password comparison with normalized password failed: %v", err)
		t.Logf("Normalized password hex: %x", []byte(normalizedPassword))
	} else {
		t.Log("Password comparison with normalized password succeeded")
	}
}

func TestSpecificHash(t *testing.T) {
	password := "test123"
	storedHash := "$2a$10$nGLZJRVyxCgPg0iDva2Om.XGetVi/ZPvvxSxgD.NC.wC2OPFipdvy"

	t.Logf("Testing with password: %s", password)
	t.Logf("Testing with stored hash: %s", storedHash)
	t.Logf("Password bytes: %v", []byte(password))
	t.Logf("Hash bytes: %v", []byte(storedHash))
	t.Logf("Password hex: %x", []byte(password))
	t.Logf("Hash hex: %x", []byte(storedHash))

	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err != nil {
		t.Errorf("Password comparison failed: %v", err)
	} else {
		t.Log("Password comparison succeeded")
	}
}
