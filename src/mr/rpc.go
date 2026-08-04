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

type ApplyTaskStatus int

const (
	Success ApplyTaskStatus = iota
	Clear
	NoIdle
)

type TaskType int

const (
	MapTask TaskType = iota
	ReduceTask
)

type GetTaskApplyReply struct {
	TaskId   int
	Type     TaskType
	Filename string
	// not used
	NReduce  int
	Status   ApplyTaskStatus
	TotalNum int
}

type CompleteTaskRequest struct {
	TaskId int
	Type   TaskType
}

type CompleteTaskReply struct {
	Success        bool
	RepeatComplete bool
}
