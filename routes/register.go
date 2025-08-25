package routes

import (
	"event-booking/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegForEvent(context *gin.Context) {

	userID := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse event id"})
		return
	}

	event, err := models.GetEventbyID(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not get event"})
		return
	}

	err = event.Register(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant register for this event"})
		return
	}
	context.JSON(http.StatusCreated, gin.H{"message": "registered"})
}

func CancleReg(context *gin.Context) {
	userID := context.GetInt64("userId")
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not parse event id"})
		return
	}
	var event models.Event
	event.ID = eventId
	err= event.CancelReg(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant cancel"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": " registration cancled"})
}
