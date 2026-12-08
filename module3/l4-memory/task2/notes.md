Кол-во аллокаций не меняется так как в тестах есть глобальная переменная

go test -v
=== RUN   TestBuildGrowing
=== RUN   TestBuildGrowing/n=0
=== RUN   TestBuildGrowing/n=1
=== RUN   TestBuildGrowing/n=10
=== RUN   TestBuildGrowing/n=1000
--- PASS: TestBuildGrowing (0.00s)
    --- PASS: TestBuildGrowing/n=0 (0.00s)
    --- PASS: TestBuildGrowing/n=1 (0.00s)
    --- PASS: TestBuildGrowing/n=10 (0.00s)
    --- PASS: TestBuildGrowing/n=1000 (0.00s)
=== RUN   TestBuildPreallocated
=== RUN   TestBuildPreallocated/n=0
=== RUN   TestBuildPreallocated/n=1
=== RUN   TestBuildPreallocated/n=10
=== RUN   TestBuildPreallocated/n=1000
--- PASS: TestBuildPreallocated (0.00s)
    --- PASS: TestBuildPreallocated/n=0 (0.00s)
    --- PASS: TestBuildPreallocated/n=1 (0.00s)
    --- PASS: TestBuildPreallocated/n=10 (0.00s)
    --- PASS: TestBuildPreallocated/n=1000 (0.00s)
=== RUN   TestAllocations
=== RUN   TestAllocations/n=1
    main_test.go:51: Growing:      1.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
=== RUN   TestAllocations/n=10
    main_test.go:51: Growing:      2.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
=== RUN   TestAllocations/n=1000
    main_test.go:51: Growing:      9.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
--- PASS: TestAllocations (0.00s)
    --- PASS: TestAllocations/n=1 (0.00s)
    --- PASS: TestAllocations/n=10 (0.00s)
    --- PASS: TestAllocations/n=1000 (0.00s)
PASS
ok      github.com/HypePizza/go-course/module3/l4-memory/task2  0.140s

и

go test -v -gcflags="-l"
=== RUN   TestBuildGrowing
=== RUN   TestBuildGrowing/n=0
=== RUN   TestBuildGrowing/n=1
=== RUN   TestBuildGrowing/n=10
=== RUN   TestBuildGrowing/n=1000
--- PASS: TestBuildGrowing (0.00s)
    --- PASS: TestBuildGrowing/n=0 (0.00s)
    --- PASS: TestBuildGrowing/n=1 (0.00s)
    --- PASS: TestBuildGrowing/n=10 (0.00s)
    --- PASS: TestBuildGrowing/n=1000 (0.00s)
=== RUN   TestBuildPreallocated
=== RUN   TestBuildPreallocated/n=0
=== RUN   TestBuildPreallocated/n=1
=== RUN   TestBuildPreallocated/n=10
=== RUN   TestBuildPreallocated/n=1000
--- PASS: TestBuildPreallocated (0.00s)
    --- PASS: TestBuildPreallocated/n=0 (0.00s)
    --- PASS: TestBuildPreallocated/n=1 (0.00s)
    --- PASS: TestBuildPreallocated/n=10 (0.00s)
    --- PASS: TestBuildPreallocated/n=1000 (0.00s)
=== RUN   TestAllocations
=== RUN   TestAllocations/n=1
    main_test.go:51: Growing:      1.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
=== RUN   TestAllocations/n=10
    main_test.go:51: Growing:      2.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
=== RUN   TestAllocations/n=1000
    main_test.go:51: Growing:      9.00 allocs/op
    main_test.go:52: Preallocated: 1.00 allocs/op
--- PASS: TestAllocations (0.00s)
    --- PASS: TestAllocations/n=1 (0.00s)
    --- PASS: TestAllocations/n=10 (0.00s)
    --- PASS: TestAllocations/n=1000 (0.00s)
PASS
ok      github.com/HypePizza/go-course/module3/l4-memory/task2  0.254s