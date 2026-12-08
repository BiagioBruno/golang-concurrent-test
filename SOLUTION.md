# Solution

The README describes two problems: the count does not always match the number
of operations, and the test takes more than 20 seconds. I changed only the two
files allowed, 'measured_worker.go' and 'main_test.go'.

## 1. The count does not always match

MeasuredWorker counted the work with 'value++' from many goroutines at once.
'value++' is not atomic: it reads the value, adds one and writes it back, so
two goroutines can read the same value and one of the increments is lost. The
WaitGroup in the test was correct, but it only waits for the goroutines to
finish: it does not protect the counter.

I added a mutex to MeasuredWorker:

- Work() calls the wrapped worker first, and takes the lock only to increment
  the counter. The work itself stays outside the lock, so it still runs in
  parallel: locking the whole call would make the goroutines run one at a
  time.
- Value() takes the lock too, since it can be called while Work() is writing.

## 2. The test takes more than 20 seconds

The tests used SlowWorker, which sleeps 5 seconds on every call. The first
test calls it three times in a row (15 seconds), and the concurrent test adds
another 5 seconds, since its goroutines sleep at the same time.

What is being tested is MeasuredWorker, not the worker it wraps, so in
'main_test.go' I replaced SlowWorker with a FakeWorker that sleeps 1
millisecond. The sleep is there on purpose: it keeps the goroutines running
at the same time, so the concurrent test still checks the counter while many
goroutines update it together, instead of goroutines that finish one after
the other.

## Result

The tests now pass in a few milliseconds, also with the race detector, which
finds no data race:

    $ go test -race -v .
    --- PASS: TestCounter (0.01s)
        --- PASS: TestCounter/processing_3_times_brings_the_counter_to_3 (0.00s)
        --- PASS: TestCounter/concurrent_processing_and_counting (0.01s)
    ok      concurrent-test 1.021s
