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
	Mapping
	Mapped
	Reducing
	Finished
)

func (s TaskStatus) String() string {
	switch s {
	case Pending:
		return "Pending"
	case Mapping:
		return "Running"
	case Mapped:
		return "Mapped"
	case Reducing:
		return "Reducing"
	case Finished:
		return "Finished"
	default:
		return fmt.Sprintf("Unknown stauts: %d", s)
	}
}

type MetaTask struct {
	filename string
	status   TaskStatus
}

type TaskPhase int

const (
	MapPhase TaskPhase = iota
	ReducePhase
)

type Coordinator struct {
	// Your definitions here.
	mu          sync.Mutex
	totalNum    int
	finishedNum int
	mappedNum   int
	timeout     time.Duration
	taskMap     map[int]*MetaTask
	nReduce     int
	phase       TaskPhase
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

func (c *Coordinator) handleTaskTimeout(taskId int, taskType TaskType) {
	// wait 10s
	time.Sleep(c.timeout)
	c.mu.Lock()
	defer c.mu.Unlock()
	if (taskType == MapTask && c.phase != MapPhase) ||
		(taskType == ReduceTask && c.phase != ReducePhase) {
		return
	}
	if task, ok := c.taskMap[taskId]; ok {
		switch task.status {
		case Mapped, Finished:
			// done
			return
		case Mapping:
			task.status = Pending
		case Reducing:
			task.status = Mapped
		default:
			log.Fatalf("Invalid status: %v \n", task.status)
		}
	} else {
		log.Fatalf("Cannot find taskId: %v \n", taskId)
	}
}

// assign a task whose status is Pending or Mapped to a worker
func (c *Coordinator) AssignTask(args *GetTaskApplyArgs, reply *GetTaskApplyReply) error {
	fmt.Println("[Call Handler] Assigning Task...")
	// lock
	c.mu.Lock()
	defer c.mu.Unlock()

	// check the phase
	if c.phase == MapPhase && c.mappedNum == c.totalNum {
		c.phase = ReducePhase
		println("  All map-tasks done, checkout it out: ")
		for i, f := range c.taskMap {
			fmt.Printf("  %v, %v, %v\n", i, f.status, f.filename)
		}

		// clear all map-tasks and build NReduce reduce-tasks based on hash value
		for k := range c.taskMap {
			delete(c.taskMap, k)
		}
		for i := range c.nReduce {
			reduceTask := &MetaTask{}
			reduceTask.status = Mapped
			c.taskMap[i] = reduceTask
		}
	} else if c.Done() {
		fmt.Println("[Quit] All tasks done, check it out: ")
		reply.Status = Clear
		for i, f := range c.taskMap {
			fmt.Printf("  %v, %v \n", i, f.status)
		}
		return nil
	}
	var taskId int

	switch c.phase {
	case MapPhase:
		if existPending, pendingTaskId := c.findPendingTask(); existPending {
			taskId = pendingTaskId
			reply.TaskId = taskId
			reply.Filename = c.taskMap[taskId].filename
			reply.NReduce = c.nReduce
			reply.TotalNum = c.totalNum
			// ** MapTask **
			reply.Type = MapTask
			c.taskMap[taskId].status = Mapping

			// set a timer for each worker
			go c.handleTaskTimeout(taskId, MapTask)
		} else {
			reply.Status = NoIdle
			fmt.Println("  No idle pending map-task")
		}
	case ReducePhase:
		if existMapped, mappedTaskId := c.findMappedTask(); existMapped {
			taskId = mappedTaskId
			reply.TaskId = taskId
			reply.Filename = c.taskMap[taskId].filename
			reply.NReduce = c.nReduce
			reply.TotalNum = c.totalNum
			// ** ReduceTask **
			reply.Type = ReduceTask
			c.taskMap[taskId].status = Reducing

			// set a timer for each worker
			go c.handleTaskTimeout(taskId, ReduceTask)
		} else {
			// no idle task for worker
			reply.Status = NoIdle
			fmt.Println("  No idle pending reduce-task")
		}
	}

	// for i, f := range c.taskMap {
	// 	fmt.Printf("  %v, %v, %v\n", i, f.status, f.filename)
	// }

	return nil
}

// Update the task status, to mapped if it is map-task, finished if reduce-task
func (c *Coordinator) CompleteTask(args *CompleteTaskRequest, reply *CompleteTaskReply) error {
	fmt.Println("[Call Handler] Completing Task...")
	c.mu.Lock()
	defer c.mu.Unlock()
	taskId := args.TaskId

	task, ok := c.taskMap[taskId]
	// short-circuit
	if !ok {
		fmt.Printf("  Cannot find the taskId: %v\n", taskId)
		return nil
	}

	switch args.Type {
	case MapTask:
		if c.phase != MapPhase {
			reply.Success = false
			return nil
		}
		switch task.status {
		case Mapping:
			task.status = Mapped
			reply.Success = true
			// ** update the counter **
			c.mappedNum += 1
			fmt.Printf("  Complete map-task successfully: %v \n", taskId)
		case Mapped:
			reply.Success = false
			reply.RepeatComplete = true
		default:
			// ! Don't count twice if a task was completed already
			reply.Success = false
			fmt.Printf("  Complete task failed: %v", taskId)
		}
	case ReduceTask:
		if c.phase != ReducePhase {
			reply.Success = false
			return nil
		}
		switch task.status {
		case Reducing:
			task.status = Finished
			reply.Success = true
			// ** update the counter **
			c.finishedNum += 1
			fmt.Printf("  Complete reduce-task successfully: %v \n", taskId)
		case Finished:
			reply.Success = false
			reply.RepeatComplete = true
		default:
			// ! Don't count twice if a task was completed already
			reply.Success = false
			fmt.Printf("  Complete task failed: %v", taskId)
		}
	default:
		reply.Success = false
	}

	fmt.Println("  === After Completed ===")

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
	if c.phase == ReducePhase && c.finishedNum == c.nReduce {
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

func (c *Coordinator) findMappedTask() (bool, int) {
	for id, input := range c.taskMap {
		if input.status == Mapped {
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
	// numbers of tasks
	c.totalNum = len(files)
	c.finishedNum = 0
	c.mappedNum = 0

	// init meta data
	c.timeout = 10 * time.Second
	c.nReduce = nReduce
	c.phase = MapPhase

	// init task map
	c.taskMap = make(map[int]*MetaTask)
	for i, f := range files {
		task := MetaTask{f, Pending}
		c.taskMap[i] = &task
	}

	c.server(sockname)
	return &c
}

// Coordinator start alone, then one or more workers through command line.
// Workers should apply for a task when idle.
