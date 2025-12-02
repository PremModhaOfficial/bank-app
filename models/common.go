package models

import "sync/atomic"

var id = atomic.Int32{}

func GetID() int32 {
	return id.Add(1)
}
