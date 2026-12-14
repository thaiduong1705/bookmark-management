package integration_tests

import (
	"bookmark-management/internal/api"
	"bookmark-management/internal/domain"
	"bookmark-management/internal/handler/response"
	"bookmark-management/internal/handler/user"
	jwt_mocks "bookmark-management/pkg/jwt/mocks"
	redisPkg "bookmark-management/pkg/redis"
	"bookmark-management/pkg/sqldb"
	"bookmark-management/pkg/utils"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestUser_CreateUser(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
	}{
		{
			name: "success",
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(user.RegisterRequest{
					DisplayName: "test display name",
					Email:       "test@gmail.com",
					Password:    "tEst@password123",
					Username:    "test_username",
				})
				req, _ := http.NewRequest(http.MethodPost, "/v1/users/register", bytes.NewBuffer(body))
				rec := httptest.NewRecorder()
				return rec, req
			},
			expectedCode: http.StatusCreated,
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := sqldb.InitMockDatabase(t)
			mockDb.AutoMigrate(&domain.User{})
			mockJwt := jwt_mocks.NewJwtUtil(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp user.RegisterResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		})
	}
}

const (
	seededUserID   = "8f14e45f-ceea-4e7a-9a3b-1c2d3e4f5a6b"
	seededUsername = "test_username"
	seededPassword = "tEst@password123"
	accessToken    = "access-token"
)

// setupDbWithUser returns a migrated in-memory database holding one user with a fixed ID and a bcrypt-hashed password.
func setupDbWithUser(t *testing.T) *gorm.DB {
	t.Helper()
	db := sqldb.InitMockDatabase(t)
	assert.NoError(t, db.AutoMigrate(&domain.User{}))
	hashed, err := utils.NewPasswordUtil().Hash(seededPassword)
	assert.NoError(t, err)
	assert.NoError(t, db.Create(&domain.User{
		ID:          seededUserID,
		Username:    seededUsername,
		Password:    hashed,
		DisplayName: "test display name",
		Email:       "test@gmail.com",
	}).Error)
	return db
}

// setupJwtValidToken returns a JWT mock that accepts accessToken as the seeded user.
func setupJwtValidToken(t *testing.T) *jwt_mocks.JwtUtil {
	mockJwt := jwt_mocks.NewJwtUtil(t)
	mockJwt.On("Validate", accessToken).Return(jwt.MapClaims{"sub": seededUserID}, nil)
	return mockJwt
}

func TestUser_Login(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupMockDb  func(t *testing.T) *gorm.DB
		setupMockJwt func(t *testing.T) *jwt_mocks.JwtUtil
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedResp user.LoginResponse
	}{
		{
			name:        "success",
			setupMockDb: setupDbWithUser,
			setupMockJwt: func(t *testing.T) *jwt_mocks.JwtUtil {
				mockJwt := jwt_mocks.NewJwtUtil(t)
				mockJwt.On("Generate", mock.MatchedBy(func(claims jwt.MapClaims) bool {
					return claims["sub"] == seededUserID
				})).Return(accessToken, nil)
				return mockJwt
			},
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(user.LoginRequest{Username: seededUsername, Password: seededPassword})
				req := httptest.NewRequest(http.MethodPost, "/v1/users/login", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedResp: user.LoginResponse{
				Message: response.NewMessage("Logged in successfully!"),
				Data:    accessToken,
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp user.LoginResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, tc.expectedResp, resp)
		})
	}
}

func TestUser_GetMyInfo(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupMockDb  func(t *testing.T) *gorm.DB
		setupMockJwt func(t *testing.T) *jwt_mocks.JwtUtil
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedData user.RegisterData
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithUser,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				req := httptest.NewRequest(http.MethodGet, "/v1/self/info", nil)
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedData: user.RegisterData{
				ID:          seededUserID,
				Username:    seededUsername,
				Email:       "test@gmail.com",
				DisplayName: "test display name",
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp user.MyInfoResponse
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			// Timestamps are set by the database, so only check that they are present.
			assert.NotEmpty(t, resp.Data.CreatedAt)
			assert.NotEmpty(t, resp.Data.UpdatedAt)
			resp.Data.CreatedAt, resp.Data.UpdatedAt = "", ""
			assert.Equal(t, tc.expectedData, resp.Data)
		})
	}
}

func TestUser_UpdateMyInfo(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		name         string
		setupMockDb  func(t *testing.T) *gorm.DB
		setupMockJwt func(t *testing.T) *jwt_mocks.JwtUtil
		setupRequest func() (*httptest.ResponseRecorder, *http.Request)
		expectedCode int
		expectedResp response.Message
		expectedUser domain.User
	}{
		{
			name:         "success",
			setupMockDb:  setupDbWithUser,
			setupMockJwt: setupJwtValidToken,
			setupRequest: func() (*httptest.ResponseRecorder, *http.Request) {
				body, _ := json.Marshal(user.UpdateMyInfoRequest{Email: "new@gmail.com", DisplayName: "new name"})
				req := httptest.NewRequest(http.MethodPut, "/v1/self/info", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+accessToken)
				return httptest.NewRecorder(), req
			},
			expectedCode: http.StatusOK,
			expectedResp: response.NewMessage("Edit current user successfully!"),
			expectedUser: domain.User{
				ID:          seededUserID,
				Username:    seededUsername,
				Email:       "new@gmail.com",
				DisplayName: "new name",
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mockRedis := redisPkg.InitMockRedis(t)
			mockDb := tc.setupMockDb(t)
			mockJwt := tc.setupMockJwt(t)
			testApiEngine := api.NewEngine(&api.Config{}, mockRedis, mockDb, mockJwt)
			rec, req := tc.setupRequest()
			testApiEngine.ServeHTTP(rec, req)
			assert.Equal(t, tc.expectedCode, rec.Code)
			var resp response.Message
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, tc.expectedResp, resp)

			// The change must actually be persisted.
			var updated domain.User
			assert.NoError(t, mockDb.First(&updated, "id = ?", seededUserID).Error)
			assert.Equal(t, tc.expectedUser.ID, updated.ID)
			assert.Equal(t, tc.expectedUser.Username, updated.Username)
			assert.Equal(t, tc.expectedUser.Email, updated.Email)
			assert.Equal(t, tc.expectedUser.DisplayName, updated.DisplayName)
		})
	}
}
