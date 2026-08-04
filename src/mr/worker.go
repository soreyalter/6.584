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
	"time"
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
	irPath := "./irtmp"
	frPath := "./fr"

	// Your worker implementation here.
	for {
		// Apply a task
		reply := CallApplyTask()
		if reply.Status == Clear {
			fmt.Println("[Quit] All tasks done.")
			return
		} else if reply.Status == NoIdle {
			println("[Waiting] No idle tasks")
			time.Sleep(10 * time.Second)
			continue
		}

		// 做map或者reduce任务
		switch reply.Type {
		case MapTask:
			// ===== Map ======
			file, err := os.Open(reply.Filename)
			if err != nil {
				log.Fatalf("cannot open %v", reply.Filename)
			}
			defer file.Close()

			content, err := io.ReadAll(file)
			if err != nil {
				log.Fatalf("cannot read %v", reply.Filename)
			}

			//   [{"hello", "1"}, {"world", "1"}, {"hello", "1"}]
			kva := mapf(reply.Filename, string(content))
			sort.Sort(ByKey(kva))

			// prepare files in advance and store the file pointers
			encoders := []*os.File{}
			renameMap := []string{}

			// ! temp files are necessary, because the coordinator would
			// ! re-assign the same task to a another worker if timeout.
			for i := range reply.NReduce {
				// mr-taskid-hash-[random]
				bucketName := fmt.Sprintf("mr-%v-%v", reply.TaskId, i)
				renameMap = append(renameMap, bucketName)
				f, err := os.CreateTemp(irPath, bucketName+"-")
				if err != nil {
					log.Fatalf("Create bucket file %v failed: %v", bucketName, err)
				}
				// encoders[hash]
				encoders = append(encoders, f)
			}

			for _, v := range kva {
				hash := ihash(v.Key) % reply.NReduce
				err := json.NewEncoder(encoders[hash]).Encode(&v)
				if err != nil {
					log.Fatalf("Failed to encode: %v", err)
				}
			}

			// ! Rename the temp files as the result after writing all lines,
			// ! using the ** atomic feature ** of os.Rename().
			// ! The slowest worker will make the final result file.
			// close and rename the mr-taskid-hash-[random] files
			for i := range reply.NReduce {
				originPath := encoders[i].Name()
				encoders[i].Close()
				// "./irtmp/mr-0-1-[random]", "./irtmp/mr-0-1"
				err := os.Rename(originPath, irPath+"/"+renameMap[i])
				if err != nil {
					log.Fatalln("rename failed")
				}
			}
		case ReduceTask:
			println("=== reduce task ===")
			kvMap := make(map[string][]string)

			for i := range reply.TotalNum {
				// in phase reduce, taskId means hash-value of phase map
				fPath := fmt.Sprintf("%v/mr-%v-%v", irPath, i, reply.TaskId)
				fmt.Printf("  [Reduce] task %v: %v \n", reply.TaskId, fPath)

				file, err := os.Open(fPath)
				if err != nil {
					// some files of hash may be not generated
					continue
				}

				// read from stream, one line per Decode()
				dec := json.NewDecoder(file)
				for {
					var kvLine KeyValue
					if err := dec.Decode(&kvLine); err != nil {
						// read until io.EOF
						break
					}
					// "apple" -> ["1", "1", "1"]
					kvMap[kvLine.Key] = append(kvMap[kvLine.Key], kvLine.Value)
				}
				file.Close()
			}

			// sort the key
			var sortedKey []string
			for k := range kvMap {
				sortedKey = append(sortedKey, k)
			}
			sort.Strings(sortedKey)

			// temp file for final result
			oFilename := fmt.Sprintf("mr-out-%v", reply.TaskId)
			fr, err := os.CreateTemp(frPath, oFilename+"-")
			if err != nil {
				log.Fatalf("Cannot create tmp file %v: %v \n", fr.Name(), err)
			}
			defer fr.Close()

			// write the final result
			for _, k := range sortedKey {
				output := reducef(k, kvMap[k])
				fmt.Fprintf(fr, "%v %v\n", k, output)
			}
			// rename the temp file
			e1 := os.Rename(fr.Name(), frPath+"/"+oFilename)
			if e1 != nil {
				log.Fatalln("rename failed.")
			}
		}
		// 提交完成map或者reduce
		CallCompleteTask(reply.TaskId, reply.Type)

	}

}

// Apply a task which can be map-task or reduce-task
func CallApplyTask() GetTaskApplyReply {
	for {
		args := GetTaskApplyArgs{}
		reply := GetTaskApplyReply{}

		ok := call("Coordinator.AssignTask", &args, &reply)
		if ok {
			switch reply.Status {
			case Success:
				fmt.Printf("[Worker] Get %v taskId: %v \n", reply.Type, reply.TaskId)
				return reply
			// case NoIdle:
			// 	time.Sleep(5 * time.Second)
			// 	return CallApplyTask()
			case Clear, NoIdle:
				// all tasks done
				return reply
			default:
				log.Fatalln("Invalid reply status.")
			}
		} else {
			log.Fatalln("CallApplyTask call failed!")
		}
	}
}

func CallCompleteTask(taskId int, taskType TaskType) {
	args := CompleteTaskRequest{}
	reply := CompleteTaskReply{}
	args.TaskId = taskId
	args.Type = taskType

	ok := call("Coordinator.CompleteTask", &args, &reply)
	if ok && reply.Success {
		fmt.Printf("[Worker] Complete taskId: %v\n", taskId)
	} else if reply.RepeatComplete {
		fmt.Printf("[CallCompleteTask] This task was completed already! \n")
	} else {
		fmt.Printf("CallCompleteTask call failed!\n")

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
