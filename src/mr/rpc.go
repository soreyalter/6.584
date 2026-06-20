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

type GetTaskApply struct {
}

type GetTaskError int

const (
	Clear GetTaskError = iota
	NoIdle
	Other
)

type GetTaskReply struct {
	filename    string
	errorStatus GetTaskError
}

type CompleteTaskRequest struct {
	filename string
}

type CompleteTaskReply struct {
	success bool
}
