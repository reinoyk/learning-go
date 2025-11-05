package BlogCreate

import (
	"github.com/gin-gonic/gin"
	"learning-go/BlogModels"
	"learning-go/initializers"
	"net/http"
)

func CreateBlog(c *gin.Context) {
	var body struct {
		Title   string
		Content string
	}
	if err := c.Bind(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

