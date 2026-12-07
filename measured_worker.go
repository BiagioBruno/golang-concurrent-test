package main

import "sync"

type MeasuredWorker struct {
	Worker
	// protects value from concurrent Work calls
	mutex sync.Mutex
	value int
}

func (m *MeasuredWorker) Work() {
	// lock only the counter, not the work
	m.Worker.Work()
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.value++
}

func (m *MeasuredWorker) Value() int {
	// lock also on read, Work may be writing
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.value
}
