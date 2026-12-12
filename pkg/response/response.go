package response

type ResponseData struct {
	Code    int         `json:"code"`    // status code
	Message string      `json:"message"` // notice error
	Data    interface{} `json:"data"`    // data response
}
