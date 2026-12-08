package httpapi

import (
	"html"
	"net/http"

	"github.com/gin-gonic/gin"

	"securedWhisker/user/internal/auth"
	"securedWhisker/user/internal/models"
)

type subscribeRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	PublicKey string `json:"publicKey"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// ValidJwtToken mirrors Symfony's UserController::validJwtToken: reports
// whether the caller currently carries a valid, resolvable JWT.
func (d *Dependencies) ValidJwtToken(c *gin.Context) {
	user := auth.CurrentUser(c)
	isConnectable := user != nil

	if isConnectable {
		JSON(c, http.StatusOK, gin.H{"message": "ok", "isConnectable": isConnectable})
		return
	}
	JSON(c, http.StatusOK, gin.H{"message": "not ok", "isConnectable": isConnectable})
}

// Subscribe mirrors Symfony's UserController::index (the /api/user/subscribe
// route): registers a new user, decrypting the client-submitted password
// with the service's RSA private key.
func (d *Dependencies) Subscribe(c *gin.Context) {
	var req subscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"ok": false, "message": "Invalid request body"})
		return
	}

	if req.Username == "" {
		JSON(c, http.StatusBadRequest, gin.H{"ok": false, "message": "Username is missing"})
		return
	}
	if req.Password == "" {
		JSON(c, http.StatusBadRequest, gin.H{"ok": false, "message": "Password is missing"})
		return
	}
	if req.PublicKey == "" {
		JSON(c, http.StatusBadRequest, gin.H{"ok": false, "message": "Public key is missing"})
		return
	}

	username := html.EscapeString(req.Username)
	password := html.EscapeString(req.Password)
	publicKey := html.EscapeString(req.PublicKey)

	decryptedPassword, err := d.RSAService.Decrypt(password)
	if err != nil {
		d.Logger.WithError(err).Warn("Unable to decrypt subscribe password")
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Something went wrong"})
		return
	}

	existing, err := d.UserRepo.FindByUsername(username)
	if err != nil {
		d.Logger.WithError(err).Error("Error while checking existing user")
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Something went wrong"})
		return
	}
	if existing != nil {
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Something went wrong"})
		return
	}

	hashedPassword, err := auth.HashPassword(decryptedPassword)
	if err != nil {
		d.Logger.WithError(err).Error("Error while hashing password")
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Something went wrong"})
		return
	}

	user := &models.User{
		Username:  username,
		Password:  hashedPassword,
		PublicKey: publicKey,
		Uniqid:    uniqid(),
	}

	if err := d.UserRepo.Create(user); err != nil {
		d.Logger.WithError(err).Error("Error while saving subscribe user")
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Something went wrong"})
		return
	}

	JSON(c, http.StatusCreated, gin.H{"ok": true, "message": "User registered successfully"})
}

// Login mirrors Symfony's CustomAuthenticator: it decrypts the submitted
// password with the service's RSA private key, verifies it against the
// stored bcrypt hash and, on success, issues a JWT.
func (d *Dependencies) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSON(c, http.StatusBadRequest, gin.H{"ok": false, "message": "Authentication failed", "token": nil})
		return
	}

	decryptedPassword, err := d.RSAService.Decrypt(req.Password)
	if err != nil {
		d.Logger.WithError(err).Debug("Unable to decrypt login password")
		JSON(c, http.StatusUnauthorized, gin.H{"ok": false, "message": "Authentication failed", "token": nil})
		return
	}

	user, err := d.UserRepo.FindByUsername(req.Username)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching user for login")
		JSON(c, http.StatusUnauthorized, gin.H{"ok": false, "message": "Authentication failed", "token": nil})
		return
	}
	if user == nil || !auth.CheckPassword(user.Password, decryptedPassword) {
		JSON(c, http.StatusUnauthorized, gin.H{"ok": false, "message": "Authentication failed", "token": nil})
		return
	}

	token, err := d.JWTService.GenerateToken(user)
	if err != nil {
		d.Logger.WithError(err).Error("Error while generating JWT")
		JSON(c, http.StatusInternalServerError, gin.H{"ok": false, "message": "Authentication failed", "token": nil})
		return
	}

	JSON(c, http.StatusOK, gin.H{
		"ok":      true,
		"message": "Authentication ok",
		"user":    user.Username,
		"token":   token,
	})
}

// GetPublicKey mirrors Symfony's UserController::getPublicKey: returns a
// user's public identity (id, username, RSA public key) by numeric id.
func (d *Dependencies) GetPublicKey(c *gin.Context) {
	userID, ok := parseUintParam(c, "userId")
	if !ok {
		JSON(c, http.StatusNotFound, gin.H{"message": "User public key not find"})
		return
	}

	user, err := d.UserRepo.FindByID(userID)
	if err != nil {
		d.Logger.WithError(err).Error("Error while fetching user public key")
		JSON(c, http.StatusInternalServerError, gin.H{"message": "Something went wrong"})
		return
	}
	if user == nil {
		JSON(c, http.StatusNotFound, gin.H{"message": "User public key not find"})
		return
	}

	JSON(c, http.StatusOK, gin.H{
		"id":        user.ID,
		"username":  user.Username,
		"publicKey": user.PublicKey,
	})
}
