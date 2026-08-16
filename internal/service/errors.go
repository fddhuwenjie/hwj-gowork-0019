package service

import "errors"

var (
	ErrNotFound       = errors.New("资源不存在")
	ErrAlreadyExists  = errors.New("资源已存在")
	ErrLoadExceeded   = errors.New("挂载项目总重量超过吊杆额定载荷")
	ErrInvalidState   = errors.New("当前状态不允许此操作")
	ErrConflict       = errors.New("同一场次同一吊杆已存在启用方案")
	ErrReferenced     = errors.New("引用的资源不存在")
)
