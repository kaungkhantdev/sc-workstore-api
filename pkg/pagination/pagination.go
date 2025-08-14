package pagination

import (
	"fmt"
	"math"

	"gorm.io/gorm"
)

type PaginationLinks struct {
	Next string `json:"next"`
	Prev string `json:"prev"`
}

type PaginationMeta struct {
	Total       int64           `json:"total"`
	Count       int             `json:"count"`
	PerPage     int             `json:"per_page"`
	CurrentPage int             `json:"current_page"`
	NextPage    int             `json:"next_page"`
	PrevPage    int             `json:"prev_page"`
	TotalPages  int             `json:"total_pages"`
	Links       PaginationLinks `json:"links"`
}

type PaginatedResponse[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}

		switch {
		case pageSize > 100:
			pageSize = 100
		case pageSize <= 0:
			pageSize = 10
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
func GetPaginatedItems[T any](
	db *gorm.DB,
	model T,
	page, pageSize int,
	preloads []string,
	conditions map[string]interface{},
) (*PaginatedResponse[T], error) {
	var items []T
	var totalCount int64

	dbModel := db.Model(&model)

	// apply preloads
	for _, preload := range preloads {
		dbModel = dbModel.Preload(preload)
	}

	// Apply conditions
	if len(conditions) > 0 {
		dbModel = dbModel.Where(conditions)
	}

	// Apply pagination
	dbModel = Paginate(page, pageSize)(dbModel)

	// Fetch the items with pagination
	if err := dbModel.Find(&items).Error; err != nil {
		return nil, err
	}

	// Get the total count of records
	db.Model(&model).Count(&totalCount)

	totalPages := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// Prepare pagination metadata
	paginationMeta := PaginationMeta{
		Total:       totalCount,
		Count:       len(items),
		PerPage:     pageSize,
		CurrentPage: page,
		NextPage:    page + 1,
		PrevPage:    page - 1,
		TotalPages:  totalPages,
		Links: PaginationLinks{
			Next: fmt.Sprintf("?page=%d&page_size=%d", page+1, pageSize),
			Prev: fmt.Sprintf("?page=%d&page_size=%d", page-1, pageSize),
		},
	}

	// Prepare the final response
	response := &PaginatedResponse[T]{
		Data: items,
		Meta: paginationMeta,
	}

	return response, nil
}
