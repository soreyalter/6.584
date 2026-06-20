package mr

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net/rpc"
	"os"
	"sort"
)

// Map functions return a slice of KeyValue.
type KeyValue struct {
	Key   string
	Value string
}

// use ihash(key) % NReduce to choose the reduce
// task number for each KeyValue emitted by Map.
func ihash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() & 0x7fffffff)
}

var coordSockName string // socket for coordinator

// main/mrworker.go calls this function.
func Worker(
	sockname string,
	mapf func(string, string) []KeyValue,
	reducef func(string, []string) string,
) {

	coordSockName = sockname

	// Your worker implementation here.
	taskId, filename, nReduce := CallApplyTask()

	// ===== Map ======
	irPath := "./irtmp"
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("cannot open %v", filename)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("cannot read %v", filename)
	}

	//   [{"hello", "1"}, {"world", "1"}, {"hello", "1"}]
	kva := mapf(filename, string(content))
	sort.Sort(ByKey(kva))

	// prepare files in advance and store the file pointers
	encoders := []*os.File{}
	renameMap := []string{}
	for i := range 10 {
		// mr-taskid-hash-[random]
		bucketName := fmt.Sprintf("mr-%v-%v", taskId, i)
		renameMap = append(renameMap, bucketName)
		f, err := os.CreateTemp(irPath, bucketName+"-")
		if err != nil {
			log.Fatalf("Create bucket file %v failed: %v", bucketName, err)
		}
		// encoders[hash]
		encoders = append(encoders, f)
	}

	for _, v := range kva {
		hash := ihash(v.Key) % nReduce
		err := json.NewEncoder(encoders[hash]).Encode(&v)
		if err != nil {
			log.Fatalf("Failed to encode: %v", err)
		}
	}

	// close and rename the mr-taskid-hash-[random] files
	for i := range 10 {
		originPath := encoders[i].Name()
		encoders[i].Close()
		err := os.Rename(originPath, irPath+"/"+renameMap[i])
		if err != nil {
			log.Fatal("rename failed")
		}
	}

	CallCompleteTask(taskId)
	// uncomment to send the Example RPC to the coordinator.
	// CallExample()

}

// example function to show how to make an RPC call to the coordinator.
//
// the RPC argument and reply types are defined in rpc.go.
func CallExample() {

	// declare an argument structure.
	args := ExampleArgs{}

	// fill in the argument(s).
	args.X = 99

	// declare a reply structure.
	reply := ExampleReply{}

	// send the RPC request, wait for the reply.
	// the "Coordinator.Example" tells the
	// receiving server that we'd like to call
	// the Example() method of struct Coordinator.
	ok := call("Coordinator.Example", &args, &reply)
	if ok {
		// reply.Y should be 100.
		fmt.Printf("reply.Y %v\n", reply.Y)
	} else {
		fmt.Printf("call failed!\n")
	}
}

func CallApplyTask() (int, string, int) {
	args := GetTaskApplyArgs{}
	reply := GetTaskApplyReply{}

	ok := call("Coordinator.AssignTask", &args, &reply)
	if ok {
		fmt.Printf("[Worker] Get taskId: %v\n", reply.TaskId)
		return reply.TaskId, reply.Filename, reply.NReduce
	} else {
		fmt.Printf("call failed!\n")
	}
	return -1, "", -1
}

func CallCompleteTask(taskId int) {
	args := CompleteTaskRequest{}
	reply := CompleteTaskReply{}
	args.TaskId = taskId

	ok := call("Coordinator.CompleteTask", &args, &reply)
	if ok {
		fmt.Printf("[Worker] Complete taskId: %v\n", taskId)
	} else {
		fmt.Printf("call failed!\n")
	}
}

// send an RPC request to the coordinator, wait for the response.
// usually returns true.
// returns false if something goes wrong.
func call(rpcname string, args interface{}, reply interface{}) bool {
	// c, err := rpc.DialHTTP("tcp", "127.0.0.1"+":1234")
	c, err := rpc.DialHTTP("unix", coordSockName)
	if err != nil {
		log.Fatal("dialing:", err)
	}
	defer c.Close()

	if err := c.Call(rpcname, args, reply); err == nil {
		return true
	}
	log.Printf("%d: call failed err %v", os.Getpid(), err)
	return false
}

type ByKey []KeyValue // ByKey 是一个命名类型，底层是 []mr.KeyValue 切片

// --- 下面是 ByKey 实现 sort.Interface 的三个方法 ---

func (a ByKey) Len() int { return len(a) }

func (a ByKey) Swap(i, j int) { a[i], a[j] = a[j], a[i] }

// Less 判断 a[i] 是否应该排在 a[j] 前面，这里是小于，所以 ai 小于 aj 那么 ai 就会排在前面
func (a ByKey) Less(i, j int) bool { return a[i].Key < a[j].Key }
