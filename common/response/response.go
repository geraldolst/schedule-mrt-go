package response 

type APIResponse struct {
	Succsess bool        `json:"success"`
	Message  string      `json:"message"`
	Data     interface{} `json:"data"`
}