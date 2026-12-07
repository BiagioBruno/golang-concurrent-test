# Solution

## Problems

1) when processing concurrently the count not always matches the expected number of operations done

'value++' is not atomic so with many goroutines some increments get lost.
The WaitGroup was ok but it only waits for the goroutines to finish.

Solution: I added a mutex in MeasuredWorker, used both in Work() and Value().

2) the test requires over 20 seconds to run

The tests used SlowWorker (5s per call): 3 calls in a row in the first test It takes them 15s, plus 5s for the concurrent one.

Solution: I added a FakeWorker in main_test.go that sleeps 1ms, so the goroutines still overlap but the tests finish in a few ms.

execution:

Biagios-MacBook-Air:task-golang-concurrent-test biagiobruno$ go test .
ok  	concurrent-test	0.188s