package station

import(
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"github.com/geraldolst/schedule-mrt-go/common/client"
)

type Service interface {
	GetAllStation() (response []StationResponse, err error)
	CheckScheduleByStationId(id string) (response []ScheduleResponse, err error)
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

func (s *service) CheckScheduleByStationId(id string) (response []ScheduleResponse, err error) {
	//layer service
	url := "https://www.jakartamrt.co.id/id/val/stasiuns"

	//hit url
	byteResponse, err := client.DoRequest(s.client, url)

	if err != nil {
		return 
	}

	// extract menjadi json hasil response 
	var schedule []Schedule
	err  = json.Unmarshal(byteResponse, &schedule)

	if err != nil {
		return 
	}

	//schedule selected by id station
	var scheduleSelected Schedule
	for _, item  := range schedule {
		if item.StationId == id {
			scheduleSelected = item
			break
		}
	}

	if (scheduleSelected.StationId == "") {
		err = errors.New("station id not found")
		return
	}

	response, err = ConvertDataToResponses(scheduleSelected)

	if err != nil {
		return 
	}

	return
}

func ConvertDataToResponses(schedule Schedule) (response []ScheduleResponse, err error){
	//convert schedule tiap stasiun
	var(
		LebakBulusTripName = "Stasiun Lebak Bulus Grab"
		BundaranHITripName = "Stasiun Bundaran HI Bank DKI"

	)

	scheduleLebakBulus := schedule.ScheduleLebakBulus
	scheduleBundaranHI := schedule.ScheduleBundaranHI

	scheduleLebakBulusTime, err := ConvertScheduleToTimeFormat(scheduleLebakBulus)
	if err != nil {
		return
	}

	scheduleBundaranHITime, err := ConvertScheduleToTimeFormat(scheduleBundaranHI)
	if err != nil {
		return
	}

	// convert to response (berikan jadwal yang masih avail untuk satu hari)
	for _, item := range scheduleLebakBulusTime{
		if item.Format("15:04") >= time.Now().Format("15:04") {
			response = append (response, ScheduleResponse{
				StationName: LebakBulusTripName,
				Time: item.Format("15:04"),
			})
		}
	}

	for _, item := range scheduleBundaranHITime{
		if item.Format("15:04") >= time.Now().Format("15:04") {
			response = append (response, ScheduleResponse{
				StationName: BundaranHITripName,
				Time: item.Format("15:04"),
			})
		}
	}
	
	return
}	


func ConvertScheduleToTimeFormat(schedule string) (response []time.Time, err error){
	var(
		parsedTime time.Time
		schedules = strings.Split(schedule, ",")
 
	)

	for _, item := range schedules {
		trimmedTime := strings.TrimSpace(item)
		if trimmedTime == "" {
			continue		
		}

		parsedTime, err = time.Parse("15:04:05", trimmedTime) //format jam:menit:detik
		if err != nil {
			err = errors.New("Invalid time format in schedule: " + trimmedTime)
			return
		}
		response = append(response, parsedTime)
	}
	return
}