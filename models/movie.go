package models

type CreateMovieRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"required,min=10,max=500"`
	// Указатель, потому что 0 — допустимое значение («0+»), а правило required
	// у Gin отклоняет нулевые значения. Для указателя required проверяет только,
	// что поле передано.
	AgeLimit *int32 `json:"age_limit" binding:"required,gte=0,lte=21"`
	Duration int32  `json:"duration" binding:"required,gt=0"`
}
