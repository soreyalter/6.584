package mr

//
// RPC definitions.
//
// remember to capitalize all names.
//

//
// example to show how to declare the arguments
// and reply for an RPC.
//

type ExampleArgs struct {
	X int
}

type ExampleReply struct {
	Y int
}

// Add your RPC definitions here.

type GetTaskApplyArgs struct {
}

type GetTaskError int

const (
	Clear GetTaskError = iota
	NoIdle
	Other
)

type GetTaskApplyReply struct {
	TaskId      int
	Filename    string
	NReduce     int
	ErrorStatus GetTaskError
}

type CompleteTaskRequest struct {
	TaskId int
}

type CompleteTaskReply struct {
	Success bool
}
