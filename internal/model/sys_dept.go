package model

import "easyuse/internal/model/entity"

type SysDeptTreeRes struct {
	*entity.TSysDept
	Children []*SysDeptTreeRes `json:"children"`
}
