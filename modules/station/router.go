package station

import (
	"net/http"
	"github.com/geraldolst/schedule-mrt-go/common/response"
	"github.com/gin-gonic/gin"
)

func Initiate (router *gin.RouterGroup){

	stationService := NewService()

	station := router.Group("/stations")

	station.GET("", func(c *gin.Context){
		//code service station
		GetAllStation(c, stationService)
	})

}

// Handle data yang diterima dari service menggunakan router
func GetAllStation(c *gin.Context, service Service){
	data, err := service.GetAllStation()

	if (err != nil){
		//handle error'
		c.JSON(http.StatusBadRequest, 
			response.APIResponse{
				Succsess: false,
				Message: err.Error(),
				Data: nil,
			},
		)
		return
	}
	//balikin response 
	c.JSON (http.StatusOK,
		response.APIResponse{
			Succsess: true,	
			Message: "Success Get All Station",
			Data: data,
		},
	)			
}
