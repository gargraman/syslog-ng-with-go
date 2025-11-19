package engine

/*
#cgo CFLAGS: -I${SRCDIR}/c
#cgo LDFLAGS: -L${SRCDIR}/c -lengine -pthread
#include "engine.h"
#include <stdlib.h>
*/
import "C"
import (
        "fmt"
        "sync"
        "unsafe"
)

var cbRegistry = struct {
        sync.RWMutex
        m map[int]chan KVPair
}{m: make(map[int]chan KVPair)}

type KVPair struct {
        K string
        V string
}

//export goKVCallback
func goKVCallback(cKey *C.char, cVal *C.char, valLen C.size_t, data C.int) {
        workerID := int(data)
        cbRegistry.RLock()
        ch, ok := cbRegistry.m[workerID]
        cbRegistry.RUnlock()
        
        if !ok {
                return
        }
        
        k := C.GoString(cKey)
        v := C.GoStringN(cVal, C.int(valLen))
        
        select {
        case ch <- KVPair{K: k, V: v}:
        default:
        }
}

func RegisterWorkerCB(workerID int, ch chan KVPair) {
        cbRegistry.Lock()
        cbRegistry.m[workerID] = ch
        cbRegistry.Unlock()
}

func UnregisterWorkerCB(workerID int) {
        cbRegistry.Lock()
        delete(cbRegistry.m, workerID)
        cbRegistry.Unlock()
}

func InitializeEngine(dbPath, modulePath string) error {
        cdb := C.CString(dbPath)
        defer C.free(unsafe.Pointer(cdb))
        cmod := C.CString(modulePath)
        defer C.free(unsafe.Pointer(cmod))
        
        rc := C.initialize_engine(cdb, cmod)
        if rc != 0 {
                return fmt.Errorf("initialize_engine failed: %d", rc)
        }
        return nil
}

func ReloadPatternDB(dbPath string, workerID int) error {
        cdb := C.CString(dbPath)
        defer C.free(unsafe.Pointer(cdb))
        
        rc := C.reload_pattern_db(cdb, C.int(workerID))
        if rc != 0 {
                return fmt.Errorf("reload_pattern_db failed: %d", rc)
        }
        return nil
}

func MatchPattern(pattern, program string, workerID int, resultChan chan KVPair) {
        cpattern := C.CString(pattern)
        defer C.free(unsafe.Pointer(cpattern))
        
        cprogram := C.CString(program)
        defer C.free(unsafe.Pointer(cprogram))
        
        C.match_pattern(cpattern, C.size_t(len(pattern)), cprogram, 
                C.size_t(len(program)), C.int(workerID))
}

func CleanupEngine() {
        C.cleanup_engine()
}
