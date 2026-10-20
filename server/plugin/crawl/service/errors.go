package service

import "errors"

var (
	errBadURL = errors.New("起始地址不正确")
	errBusy   = errors.New("上一次抓取还没结束")
)
