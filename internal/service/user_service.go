package service

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aatapu/orderbill_backend/internal/config"
	"github.com/aatapu/orderbill_backend/internal/models"
	"github.com/aatapu/orderbill_backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
	config   *config.Config
}

func NewUserService(userRepo *repository.UserRepository, cfg *config.Config) *UserService {
	return &UserService{
		userRepo: userRepo,
		config:   cfg,
	}
}

// hashPassword creates a bcrypt hash of the password
func (s *UserService) hashPassword(password string) (string, error) {
	// Trim any whitespace and normalize the password
	password = strings.TrimSpace(password)
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	log.Printf("[Service] Hashing password")
	log.Printf("[Service] Input password: %s", password)
	log.Printf("[Service] Input password bytes: %v", []byte(password))

	// Generate hash with default cost
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %v", err)
	}

	hashedStr := string(hashedBytes)
	log.Printf("[Service] Generated hash: %s", hashedStr)
	log.Printf("[Service] Hash bytes: %v", []byte(hashedStr))

	// Verify the hash immediately
	err = bcrypt.CompareHashAndPassword(hashedBytes, []byte(password))
	if err != nil {
		return "", fmt.Errorf("hash verification failed: %v", err)
	}

	log.Printf("[Service] Hash verification succeeded")
	return hashedStr, nil
}

// comparePasswords compares a hashed password with a plain password
func (s *UserService) comparePasswords(hashedPassword, plainPassword string) error {
	// Trim any whitespace and normalize the password
	plainPassword = strings.TrimSpace(plainPassword)
	if plainPassword == "" {
		return errors.New("password cannot be empty")
	}

	log.Printf("[Service] Comparing passwords")
	log.Printf("[Service] Plain password: %s", plainPassword)
	log.Printf("[Service] Plain password bytes: %v", []byte(plainPassword))
	log.Printf("[Service] Hash: %s", hashedPassword)
	log.Printf("[Service] Hash bytes: %v", []byte(hashedPassword))

	// Get the cost from the hash
	cost, err := bcrypt.Cost([]byte(hashedPassword))
	if err != nil {
		log.Printf("[Service] Error getting hash cost: %v", err)
		return errors.New("invalid password hash")
	}
	log.Printf("[Service] Hash cost: %d", cost)

	// Generate a new hash with the same cost for comparison
	newHash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), cost)
	if err != nil {
		log.Printf("[Service] Error generating comparison hash: %v", err)
		return errors.New("invalid password")
	}
	log.Printf("[Service] Generated comparison hash: %s", string(newHash))
	log.Printf("[Service] Comparison hash bytes: %v", []byte(newHash))

	// Compare the original hash with the plain password
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		log.Printf("[Service] Password comparison failed: %v", err)

		// Try comparing with a new hash
		err = bcrypt.CompareHashAndPassword(newHash, []byte(plainPassword))
		if err != nil {
			log.Printf("[Service] New hash comparison failed: %v", err)
		} else {
			log.Printf("[Service] New hash comparison succeeded (but original failed)")
		}

		return errors.New("invalid password")
	}

	log.Printf("[Service] Password comparison succeeded")
	return nil
}

func (s *UserService) Register(req *models.RegisterRequest) (*models.User, error) {
	log.Printf("[Service] Starting user registration for email: %s", req.Email)

	// Validate input
	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	req.Password = strings.TrimSpace(req.Password)
	req.ConfirmPassword = strings.TrimSpace(req.ConfirmPassword)
	req.Phone = strings.TrimSpace(req.Phone)

	if req.Email == "" || req.Password == "" || req.Name == "" || req.Phone == "" {
		return nil, errors.New("all fields are required")
	}

	if req.Password != req.ConfirmPassword {
		return nil, errors.New("passwords do not match")
	}

	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil && err != mongo.ErrNoDocuments {
		log.Printf("[Service] Error checking existing user: %v", err)
		return nil, err
	}
	if existingUser != nil {
		log.Printf("[Service] User already exists with email: %s", req.Email)
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[Service] Error hashing password: %v", err)
		return nil, err
	}

	// Store hash as string
	hashedPassword := string(hashedBytes)
	log.Printf("[Service] Generated hash: %s", hashedPassword)
	log.Printf("[Service] Hash length: %d", len(hashedPassword))

	// Verify the hash immediately
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password))
	if err != nil {
		log.Printf("[Service] Hash verification failed: %v", err)
		return nil, fmt.Errorf("hash verification failed: %v", err)
	}
	log.Printf("[Service] Hash verification succeeded")

	user := &models.User{
		ID:        primitive.NewObjectID(),
		Name:      req.Name,
		Email:     req.Email,
		Phone:     req.Phone,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = s.userRepo.Create(user)
	if err != nil {
		log.Printf("[Service] Error creating user: %v", err)
		return nil, err
	}

	log.Printf("[Service] User registered successfully: %s", user.Email)
	return user, nil
}

func (s *UserService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	log.Printf("[Service] Starting login process for email: %s", req.Email)

	// Validate input
	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Password == "" {
		log.Printf("[Service] Login failed: empty email or password")
		return nil, errors.New("email and password are required")
	}

	user, err := s.userRepo.FindByEmail(req.Email)
	if err == mongo.ErrNoDocuments {
		log.Printf("[Service] User not found with email: %s", req.Email)
		return nil, errors.New("invalid email or password")
	}
	if err != nil {
		log.Printf("[Service] Database error while finding user: %v", err)
		return nil, err
	}

	// Debug information
	log.Printf("[Service] Retrieved user: %+v", user)
	log.Printf("[Service] Stored hash: %s", user.Password)
	log.Printf("[Service] Hash length: %d", len(user.Password))
	log.Printf("[Service] Input password: %s", req.Password)

	// Compare passwords using bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		log.Printf("[Service] Password comparison failed: %v", err)
		return nil, errors.New("invalid email or password")
	}

	log.Printf("[Service] Password verification succeeded")

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		log.Printf("[Service] Token generation failed: %v", err)
		return nil, fmt.Errorf("error generating token: %v", err)
	}

	log.Printf("[Service] JWT token generated successfully")

	return &models.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *UserService) generateToken(user *models.User) (string, error) {
	log.Printf("[Service] Generating JWT token for user: %s", user.Email)

	claims := jwt.MapClaims{
		"user_id": user.ID.Hex(),
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * time.Duration(s.config.JWT.ExpiryHours)).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.config.JWT.SecretKey))
	if err != nil {
		log.Printf("[Service] Error signing JWT token: %v", err)
		return "", err
	}

	log.Printf("[Service] JWT token generated successfully")
	return signedToken, nil
}

func (s *UserService) TestStoredHash(email, testPassword string) error {
	log.Printf("[Service] Testing hash comparison for email: %s", email)

	// Get user from MongoDB
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return fmt.Errorf("error finding user: %v", err)
	}

	storedHash := user.Password

	log.Printf("[Service] Testing stored hash: %s", storedHash)
	log.Printf("[Service] Against password: %s", testPassword)
	log.Printf("[Service] Stored hash length: %d", len(storedHash))
	log.Printf("[Service] First few bytes of stored hash: %v", []byte(storedHash)[:10])

	// Try direct comparison first
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(testPassword))
	if err != nil {
		log.Printf("[Service] Direct hash comparison failed: %v", err)

		// Generate a new hash with same password
		newHash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("error generating new hash: %v", err)
		}

		log.Printf("[Service] New hash would be: %s", string(newHash))
		log.Printf("[Service] New hash length: %d", len(string(newHash)))
		log.Printf("[Service] First few bytes of new hash: %v", newHash[:10])

		// Compare the hashes character by character
		if len(storedHash) != len(string(newHash)) {
			log.Printf("[Service] Hash lengths don't match: stored=%d vs new=%d", len(storedHash), len(string(newHash)))
		}

		// Try to extract and compare costs
		storedCost, err := bcrypt.Cost([]byte(storedHash))
		if err != nil {
			log.Printf("[Service] Error getting stored hash cost: %v", err)
		} else {
			log.Printf("[Service] Stored hash cost: %d", storedCost)
		}

		newCost, err := bcrypt.Cost(newHash)
		if err != nil {
			log.Printf("[Service] Error getting new hash cost: %v", err)
		} else {
			log.Printf("[Service] New hash cost: %d", newCost)
		}

		return fmt.Errorf("hash comparison failed")
	}

	log.Printf("[Service] Hash comparison successful!")
	return nil
}
