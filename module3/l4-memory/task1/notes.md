
dmitriy@MacBook-Air-Dmitriy task1 % go build -gcflags="-m" main.go 
# command-line-arguments
./main.go:5:6: can inline sumLocal
./main.go:10:6: can inline sumPointer
./main.go:15:6: can inline increment
./main.go:20:17: inlining call to sumLocal
./main.go:21:13: inlining call to fmt.Println
./main.go:23:25: inlining call to sumPointer
./main.go:23:13: inlining call to fmt.Println
./main.go:26:11: inlining call to increment
./main.go:27:13: inlining call to fmt.Println
./main.go:11:2: moved to heap: sum
./main.go:15:16: p does not escape
./main.go:21:13: ... argument does not escape
./main.go:21:14: sum escapes to heap
./main.go:23:13: ... argument does not escape
./main.go:23:14: *(~r0) escapes to heap
./main.go:27:13: ... argument does not escape
./main.go:27:14: p escapes to heap
dmitriy@MacBook-Air-Dmitriy task1 % 

Таким образом переменная sum в функции sumPointer сохраняется в куче. 

dmitriy@MacBook-Air-Dmitriy task1 % go build -gcflags="-m -l" main.go
# command-line-arguments
./main.go:11:2: moved to heap: sum
./main.go:15:16: p does not escape
./main.go:21:13: ... argument does not escape
./main.go:21:14: sum escapes to heap
./main.go:23:13: ... argument does not escape
./main.go:23:14: *sumPointer(1, 1) escapes to heap
./main.go:27:13: ... argument does not escape
./main.go:27:14: p escapes to heap
dmitriy@MacBook-Air-Dmitriy task1 % 

Тут так же переменная сохраняется в куче, однако inline функций нет.

dmitriy@MacBook-Air-Dmitriy task1 % go build -gcflags="-m -l" main.go
# command-line-arguments
./main.go:9:2: moved to heap: sum
./main.go:13:16: p does not escape
dmitriy@MacBook-Air-Dmitriy task1 %  
  
В этом случае мы заменили fmt.Println() на println(). И получили только то что sum сохраняется в куче. а p не убегает никуда.