package lock

import (
	"time"

	"6.5840/kvsrv1/rpc"
	kvtest "6.5840/kvtest1"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck kvtest.IKVClerk
	// You may add code here
	id   string
	name string
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// This interface supports multiple locks by means of the
// lockname argument; locks with different names should be
// independent.
func MakeLock(ck kvtest.IKVClerk, lockname string) *Lock {
	lk := &Lock{
		ck:   ck,
		name: lockname,
		id:   kvtest.RandValue(8),
	}
	// You may add code here
	return lk
}

func (lk *Lock) Acquire() {
	// Your code here
	for {
		value, ver, err := lk.ck.Get(lk.name)
		// 还没有锁 或者 已经有了这个锁并且没有人在用这个锁
		if err == rpc.ErrNoKey || value == "" {
			// 这里依赖 Get 在 NoKey 情况下返回的 ver 要是0，因为 Put 新建要求版本号是 0
			putErr := lk.ck.Put(lk.name, lk.id, ver)
			if putErr == rpc.OK {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (lk *Lock) Release() {
	// Your code here
	for {
		value, ver, err := lk.ck.Get(lk.name)
		if err == rpc.OK && value == lk.id {
			putErr := lk.ck.Put(lk.name, "", ver)
			if putErr == rpc.OK {
				return
			}
		} else {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
