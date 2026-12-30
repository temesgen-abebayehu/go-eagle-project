package workerpool

import "context"

type Task func(context.Context) error

type Pool interface {
	Start()
	Submit(Task) error
	Stop(context.Context) error
}
