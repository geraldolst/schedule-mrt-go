package station

import(
	"encoding/json"
	"net/http"
	"time"
	"github.com/geraldolst/schedule-mrt-go/common/client"
)

type Service interface {
	GetAllStation() (response []StationResponse, err error)
}

type service struct {
	client *http.Client

}

func NewService() Service {
	return &service{
		client: &http.Client{
			Timeout: time.Second * 10,
		},
		
	}
}

func (s *service) GetAllStation() (response []StationResponse, err error) {
	//layer service
	url := "https://www.jakartamrt.co.id/id/val/stasiuns"

	//hit url
	byteResponse, err := client.DoRequest(s.client, url)

	if err != nil {
		return 
	}

	// extract menjadi json hasil response 
	var stations []Station
	err  = json.Unmarshal(byteResponse, &stations)

	//parse response nid menjadi id 
	for _, item  := range stations {
		response = append(response, StationResponse{
			Id : item.Id,
			Name : item.Name, 
		})
	}
	return 
}