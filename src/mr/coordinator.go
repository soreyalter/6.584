package mr

import (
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

type Coordinator struct {
	// Your definitions here.
	mu      sync.Mutex
	total   int
	dones   int
	timeout time.Duration
	taskMap map[string]TaskStatus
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

func (c *Coordinator) AssignTask(args *GetTaskApply, reply *GetTaskReply) error {
	// lock
	c.mu.Lock()
	// make sure unlocked wherever the funcition returns or quit
	defer c.mu.Unlock()

	ok, filename := c.findPendingTask()
	// shift a task from c.pendings
	if ok {
		reply.filename = filename
		c.taskMap[filename] = Running
		c.mu.Unlock()
	} else {
		reply.errorStatus = NoIdle
		c.mu.Unlock()
		return nil
	}

	// set a timer for each worker
	go func() {
		// wait 10s
		time.Sleep(c.timeout)
		c.mu.Lock()
		defer c.mu.Unlock()
		if status, ok := c.taskMap[filename]; ok && status == Running {
			// return to pending waiting for another worker
			c.taskMap[filename] = Pending
			c.mu.Unlock()
		}
		c.mu.Unlock()
	}()

	return nil
}

func (c *Coordinator) CompleteTask(args *CompleteTaskRequest, reply *CompleteTaskReply) error {
	filename := args.filename
	c.mu.Lock()
	defer c.mu.Unlock()

	if status, ok := c.taskMap[filename]; ok && status == Pending {
		c.taskMap[filename] = Finished
		c.dones += 1
		reply.success = true
	} else {
		reply.success = false
	}

	c.mu.Unlock()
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

func (c *Coordinator) findPendingTask() (bool, string) {
	for file, status := range c.taskMap {
		if status == Pending {
			return true, file
		}
	}
	return false, ""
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
	// init task map
	c.taskMap = make(map[string]TaskStatus)
	for _, f := range files {
		c.taskMap[f] = Pending
	}

	c.server(sockname)
	return &c
}

// Coordinator start alone, then one or more workers through command line.
// Workers should apply for a task when idle.
