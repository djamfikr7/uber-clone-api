package http

import (
	"net/http"

	"github.com/fi/uber-clone/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	createUserUC        *usecase.CreateUserUseCase
	getProfileUC        *usecase.GetProfileUseCase
	updateProfileUC     *usecase.UpdateProfileUseCase
	deleteAccountUC     *usecase.DeleteAccountUseCase
	getAddressesUC      *usecase.GetAddressesUseCase
	createAddressUC     *usecase.CreateAddressUseCase
	updateAddressUC     *usecase.UpdateAddressUseCase
	deleteAddressUC     *usecase.DeleteAddressUseCase
	setDefaultAddressUC *usecase.SetDefaultAddressUseCase
}

func NewUserHandler(
	createUserUC *usecase.CreateUserUseCase,
	getProfileUC *usecase.GetProfileUseCase,
	updateProfileUC *usecase.UpdateProfileUseCase,
	deleteAccountUC *usecase.DeleteAccountUseCase,
	getAddressesUC *usecase.GetAddressesUseCase,
	createAddressUC *usecase.CreateAddressUseCase,
	updateAddressUC *usecase.UpdateAddressUseCase,
	deleteAddressUC *usecase.DeleteAddressUseCase,
	setDefaultAddressUC *usecase.SetDefaultAddressUseCase,
) *UserHandler {
	return &UserHandler{
		createUserUC:        createUserUC,
		getProfileUC:        getProfileUC,
		updateProfileUC:     updateProfileUC,
		deleteAccountUC:     deleteAccountUC,
		getAddressesUC:      getAddressesUC,
		createAddressUC:     createAddressUC,
		updateAddressUC:     updateAddressUC,
		deleteAddressUC:     deleteAddressUC,
		setDefaultAddressUC: setDefaultAddressUC,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req usecase.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.createUserUC.Execute(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	profile, err := h.getProfileUC.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	var req usecase.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.updateProfileUC.Execute(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) DeleteAccount(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	err := h.deleteAccountUC.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "account deleted successfully"})
}

func (h *UserHandler) GetAddresses(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	addresses, err := h.getAddressesUC.Execute(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, addresses)
}

func (h *UserHandler) CreateAddress(c *gin.Context) {
	userID := c.Param("userId")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	var req usecase.CreateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	address, err := h.createAddressUC.Execute(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, address)
}

func (h *UserHandler) UpdateAddress(c *gin.Context) {
	userID := c.Param("userId")
	addressID := c.Param("addressId")
	if userID == "" || addressID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id and address id are required"})
		return
	}

	var req usecase.UpdateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	address, err := h.updateAddressUC.Execute(c.Request.Context(), userID, addressID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, address)
}

func (h *UserHandler) DeleteAddress(c *gin.Context) {
	userID := c.Param("userId")
	addressID := c.Param("addressId")
	if userID == "" || addressID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id and address id are required"})
		return
	}

	err := h.deleteAddressUC.Execute(c.Request.Context(), userID, addressID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "address deleted successfully"})
}

func (h *UserHandler) SetDefaultAddress(c *gin.Context) {
	userID := c.Param("userId")
	addressID := c.Param("addressId")
	if userID == "" || addressID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id and address id are required"})
		return
	}

	err := h.setDefaultAddressUC.Execute(c.Request.Context(), userID, addressID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "default address set successfully"})
}
