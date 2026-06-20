package mr

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
	"os"
	"sync"
	"time"
)

type TaskStatus int

const (
	Pending TaskStatus = iota
	Running
	Finished
)

func (s TaskStatus) String() string {
	switch s {
	case Pending:
		return "Pending"
	case Running:
		return "Running"
	case Finished:
		return "Finished"
	default:
		return fmt.Sprintf("Unknown stauts: %d", s)
	}
}

type Task struct {
	filename string
	status   TaskStatus
}

type Coordinator struct {
	// Your definitions here.
	mu      sync.Mutex
	total   int
	dones   int
	timeout time.Duration
	taskMap map[int]*Task
	nReduce int
}

// Your code here -- RPC handlers for the worker to call.

// an example RPC handler.
//
// the RPC argument and reply types are defined in rpc.go.
func (c *Coordinator) Example(args *ExampleArgs, reply *ExampleReply) error {
	reply.Y = args.X + 1
	return nil
}

// start a thread that listens for RPCs from worker.go
func (c *Coordinator) server(sockname string) {
	rpc.Register(c)
	rpc.HandleHTTP()

	// prevent conflicts
	os.Remove(sockname)

	l, e := net.Listen("unix", sockname)
	if e != nil {
		log.Fatalf("listen error %s: %v", sockname, e)
	}
	go http.Serve(l, nil)
}

func (c *Coordinator) AssignTask(args *GetTaskApplyArgs, reply *GetTaskApplyReply) error {
	fmt.Println("[Call Handler] Assigning Task...")
	// lock
	c.mu.Lock()
	// make sure unlocked wherever the funcition returns or quit
	defer c.mu.Unlock()

	ok, id := c.findPendingTask()
	// shift a task from c.pendings
	if ok {
		reply.TaskId = id
		reply.Filename = c.taskMap[id].filename
		reply.NReduce = c.nReduce
		c.taskMap[id].status = Running
	} else {
		reply.ErrorStatus = NoIdle
		return nil
	}

	// set a timer for each worker
	go func() {
		// wait 10s
		time.Sleep(c.timeout)
		c.mu.Lock()
		defer c.mu.Unlock()
		if task, ok := c.taskMap[id]; ok && task.status == Running {
			// return to pending waiting for another worker
			task.status = Pending
		}
	}()

	for i, f := range c.taskMap {
		fmt.Printf("  %v, %v, %v\n", i, f.status, f.filename)
	}

	return nil
}

func (c *Coordinator) CompleteTask(args *CompleteTaskRequest, reply *CompleteTaskReply) error {
	fmt.Println("[Call Handler] Completing Task...")
	taskId := args.TaskId
	c.mu.Lock()
	defer c.mu.Unlock()

	if task, ok := c.taskMap[taskId]; ok && task.status == Running {
		task.status = Finished
		c.dones += 1
		reply.Success = true
	} else {
		reply.Success = false
	}

	fmt.Println("=== After Completed ===")

	for i, f := range c.taskMap {
		fmt.Printf("  %v, %v, %v\n", i, f.status, f.filename)
	}
	return nil
}

// main/mrcoordinator.go calls Done() periodically to find out
// if the entire job has finished.
func (c *Coordinator) Done() bool {
	ret := false

	// Your code here.
	if c.dones == c.total {
		ret = true
	}
	return ret
}

func (c *Coordinator) findPendingTask() (bool, int) {
	for id, input := range c.taskMap {
		if input.status == Pending {
			return true, id
		}
	}
	return false, -1
}

// create a Coordinator.
// main/mrcoordinator.go calls this function.
// nReduce is the number of reduce tasks to use.
func MakeCoordinator(sockname string, files []string, nReduce int) *Coordinator {
	c := Coordinator{}

	// Your code here.
	c.total = len(files)
	c.dones = 0
	c.timeout = 10 * time.Second
	c.nReduce = nReduce

	// init task map
	c.taskMap = make(map[int]*Task)
	for i, f := range files {
		task := Task{f, Pending}
		c.taskMap[i] = &task
	}

	c.server(sockname)
	return &c
}

// Coordinator start alone, then one or more workers through command line.
// Workers should apply for a task when idle.
