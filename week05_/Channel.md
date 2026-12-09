

---

### Nil channel блокирует выполнение
Такой канал нельзя использовать для отправки и получения. Операции с ним будут блокироваться.

```go
var ch chan int
ch <- 1   // блокировка
<-ch      // блокировка

ch = make(chan int)
ch <- 1
```

### Nil channel: блокировка навсегда

- Отправка в nil channel:
nil channel блокирует goroutine навсегда
```go
var ch chan int
ch <- 1 // goroutine блокируется навсегда
```

nil channel Чтение и запись блокируются, закрытие вызывает panic

#### Запись в nil channel (write to nil channel -> blocks)
```go
var ch chan int
ch <- 10
```
Схема: sender -> nil channel -> блокируется
Отправитель ждёт бесконечно, потому что канала для передачи по сути нет.

#### Чтение из nil channel (read from nil channel -> blocks)
```go
var ch chan int
value := <-ch
```
Схема: nil channel -> receiver -> блокируется
Получатель ждёт данные бесконечно, но получить их неоткуда.

#### close(nil channel) (close(nil channel) -> panic)
```go
var ch chan int
close(ch)
```
nil channel -> ! -> panic: close of nil channel
Закрывать nil channel нельзя.

- send в nil channel: блокируется
- receive из nil channel: блокируется
- close(nil channel): panic

инициализируйте канал через make, потом используйте
```go
ch := make(chan int)
```

вместо panic, тихий ступор.

```go
var ch chan int

ch <- 10 // запись в nil channel - горутина заблокируется blocks

value := <-ch
fmt.Println(value) // чтение из nil channel - блокировка blocks

close(ch) // panic
```

nil channel используется в конкурентном коде, чтобы выключить ветку select.

канал можно присвоить в nil, и тогда соответствующий case больше не будет участвовать в выборе.
