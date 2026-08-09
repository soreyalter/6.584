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

type getResultType struct {
	val string
	ver rpc.Tversion
	err rpc.Err
}

func (lk *Lock) waitGet() getResultType {
	c := make(chan getResultType)
	go func() {
		val, ver, err := lk.ck.Get(lk.name)
		c <- getResultType{
			val: val,
			ver: ver,
			err: err,
		}
	}()
	res := <-c
	return res
}

func (lk *Lock) waitPut(value string, version rpc.Tversion) rpc.Err {
	c := make(chan rpc.Err)
	go func() {
		c <- lk.ck.Put(lk.name, value, version)
	}()
	res := <-c
	return res
}

func (lk *Lock) Acquire() {
	// Your code here
	for {
		res := lk.waitGet()
		// the lock does not exist or is free
		if res.err == rpc.ErrNoKey || res.val == "" {
			// Get returns value="" version=0 when no key, and is compatible with Put
			putErr := lk.waitPut(lk.id, res.ver)
			switch putErr {
			case rpc.OK:
				return
			case rpc.ErrMaybe:
				maybe := lk.waitGet()
				if maybe.err == rpc.OK && maybe.val == lk.id {
					return
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (lk *Lock) Release() {
	// Your code here
	for {
		getres := lk.waitGet()

		// make sure the lock is yours
		if getres.err == rpc.OK && getres.val == lk.id {
			puterr := lk.waitPut("", getres.ver)
			switch puterr {
			case rpc.OK:
				return
			case rpc.ErrMaybe:
				maybe := lk.waitGet()
				if maybe.err == rpc.OK && maybe.val != lk.id {
					return
				}
			}
		} else {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
