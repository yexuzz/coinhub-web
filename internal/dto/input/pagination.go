package input

type Pagination struct {
	Page int `form:"page"`
	Size int `form:"size"`
}

func (p *Pagination) SetDefaultPagination() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = 10
	}
}
