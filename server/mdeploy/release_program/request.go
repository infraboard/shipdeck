package releaseprogram

import "github.com/infraboard/mcube/v2/http/request"

func NewQueryReleaseProgramRequest() *QueryReleaseProgramRequest {
	return &QueryReleaseProgramRequest{PageRequest: request.NewDefaultPageRequest()}
}

func NewCreateReleaseProgramRequest() *CreateReleaseProgramRequest {
	return &CreateReleaseProgramRequest{}
}
