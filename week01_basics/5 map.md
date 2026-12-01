### Map
тип данных. встроенный хэш или словарь. Коллекция пар ключ-значение, в которых хранятся данные. Ключи уникальны.
Ключи сопоставимого типа – примитивные типы (строки, целые числа), определяется языком, а не создается путем объединения других типов.
Значения любым типом данных.

Map — структура данных, где каждое значение лежит по своему ключу.

map — встроенная структура данных для хранения пар ключ-значение. associative array.

Для быстрого поиска значений по индексу (ключу).
Для хранения связанных данных.

Сохранить карту пользователей, проиндексированную по ID пользователя, со значением объект пользователя.

```go
sammy := map[string]string{"name": "Sammy", "animal": "shark", "color": "blue", "location": "ocean"}

fmt.Println(sammy["color"])
```

список пользователей:

[]User{...}

users := map[int]string{
    1: "Niyaz",
    2: "Mark",
}

users[1] и сразу получаешь нужное значение.

map решает конкретную задачу: быстро получить данные по ключу без перебора.

В отличие от slice, где доступ идёт по индексу, в map важен не порядок, а сам ключ. Ты не перебираешь данные, а сразу обращаешься к нужному значению.

```go
users := map[int]string{
    1: "Niyaz",
    2: "Mark",
}

fmt.Println(users[1]) // Niyaz
```

slice (array/list) - поиск по значению - перебор всех элементов.
Сложность поиска O(n). В худшем случае проверка всех элементов

map (hash-table) - поиск по ключу - прямой доступ.
key user_42 -> hash-func hash(key) -> index (bucket) -> buckets, получаем индекс нужного бакета -> достаём оттуда значение.
Найдено за 1 шаг. Сложность поиска O(1). Прямой доступ по ключу, независимо от размера данных.


Map проходят быстро. Объявили map[string]int, положили значение по ключу, прочитали, удалили через delete и пошли дальше. На первых задачах кажется, что тема простая.

panic: assignment to entry in nil map. Потом не понимаешь, почему range каждый раз отдаёт ключи в разном порядке. Потом кто-то на собеседовании спрашивает, почему нельзя взять адрес &m[key]. А потом в проде прилетает fatal error: concurrent map writes.


```go
ages := map[string]int{
    "Niyaz": 30,
    "Mark":  24,
}

fmt.Println(ages["Niyaz"]) // 30
```

Ключом строка, значением — число. По ключу быстро получить значение, обновить его или удалить.

Общий вид типа:

```go
map[KeyType]ValueType

map[string]int
map[int]string
map[string][]int
map[UserID]User
map[Point]bool
```

Ключ KeyType должен быть сравнимым типом. Значение ValueType может быть почти любым: числом, строкой, структурой, слайсом, другой map, указателем, интерфейсом.


Map используют, где нужно быстро находить данные по ключу.

посчитать частоту слов в строке
хранить пользователей по ID
сделать set через map[string]bool или map[string]struct{}
сгруппировать элементы по признаку
хранить кеш
построить индекс для быстрого поиска
собрать данные из slice в map для дальнейшей обработки

подсчёта слов:

```go
words := []string{"go", "map", "go", "slice", "map", "go"}
counts := make(map[string]int)

for _, word := range words {
    counts[word]++
}

fmt.Println(counts) // map[go:3 map:2 slice:1]
```

если ключа ещё нет, чтение вернёт zero value для типа значения. Для int это 0, поэтому counts[word]++ работает даже для нового слова.

```go
m := make(map[string]int)

m["go"] = 1
fmt.Println(m["go"])
```

make создаёт и инициализирует внутреннюю hash table. После этого в map можно писать.

Если значения известны заранее, удобнее использовать map literal:

```go
statusCodes := map[int]string{
    200: "OK",
    404: "Not Found",
    500: "Internal Server Error",
}
```

создать и пустую map:
m := map[string]int{}

Она уже инициализирована, в неё можно писать.

С hint по размеру
Если заранее понятно, сколько примерно элементов будет в map, можно передать hint:

users := make(map[int]User, 10_000)
Это не точная длина, а подсказка рантайму. Go заранее выделит больше места, чтобы map реже росла при вставках.

len(users) // количество элементов, а не capacity
У map нет cap, как у slice. Второй аргумент в make(map[K]V, n) — hint, а не длина.

nil map читать можно, а писать нельзя
Zero value для map — nil.

```go
var m map[string]int
fmt.Println(m == nil) // true
```

Из nil map можно читать:

```go
var m map[string]int // m == nil

fmt.Println(m["missing"]) // 0
fmt.Println(len(m))        // 0

for k, v := range m {
    fmt.Println(k, v)      // не выполнится ни разу
}
```

m (nil) -> память (нет сткурутры map)

писать в nil map нельзя:

```go
var m map[string]int
m["go"] = 1 // panic: assignment to entry in nil map


// Initialized map
m := make(map[string]int) // m != nil
m["go"] = 1

m := map[string]int{}
m["go"] = 1
```

m (pointer) -> память (map header[hash seed, B, count, buckets]) -> buckets

nil map ведёт себя как пустая при чтении, но не готова к записи.

Как получить get значение из map

Если ключа нет, Go вернёт zero value типа значения.

```go
m := map[string]int{
    "a": 10,
}

fmt.Println(m["a"]) // 10
fmt.Println(m["b"]) // 0
```

ключа нет или ключ есть, но значение равно zero value? В обоих случаях 0, но смысл разный.

```go
scores := map[string]int{
    "alex": 0,
}

fmt.Println(scores["alex"]) // 0
fmt.Println(scores["mark"]) // 0


value, ok := scores["alex"]
if ok {
    fmt.Println("key exists", value)
} else {
    fmt.Println("key not found")
}
```

Если значение не нужно, а нужно только проверить ключ:
паттерн для golang map get и проверки ключей.
```go
_, ok := scores["alex"]


m := make(map[string]int)

m["go"] = 1     // добавили
m["go"] = 2     // обновили
```

Если ключа не было, он появится. Если был — значение заменится.

Для счётчиков инкремент:

```go
views := make(map[string]int)
views["/blog/go-map"]++
```

Если ключа не было, чтение вернёт 0, потом ++ сделает 1.

map delete ключ

```go
delete(m, "go")
// "go" -> -
```

Если ключа нет, ошибки не будет.

```go
m := map[string]int{
    "go": 1,
}

delete(m, "missing") // ok
```

delete работает и с nil map:

```go
var m map[string]int
delete(m, "go") // ok
```

Удаление не гарантирует немедленного возврата памяти ОС. Если map была большой, а потом из неё удалили почти всё, память может остаться за внутренними структурами. Для таких случаев иногда создать новую map и переложить туда нужные данные.

len(m) возвращает количество пар ключ-значение:

```go
m := map[string]int{
    "a": 1,
    "b": 2,
}

fmt.Println(len(m)) // 2


var m map[string]int
fmt.Println(len(m)) // 0
```

тип Ключа map должен быть comparable, его можно сравнить через ==.

string
int, int64, uint64 и другие числа
bool
указатели
каналы
структуры, если все их поля сравнимы
массивы, если элементы сравнимы

Нельзя использовать как ключ:
slice
map
function
struct, если внутри есть slice, map или function

```go
m := make(map[[]int]string) // invalid map key type []int
```

Slice нельзя сравнить через ==, кроме сравнения с nil, поэтому он не может быть ключом.

golang map struct: структура как ключ
Struct как ключ, если все поля сравнимы.
удобно, когда ключ состоит из нескольких частей.

Плохой вариант через вложенную map:

```go
hits := make(map[string]map[string]int)
```

Для записи придётся проверять внутреннюю map:

```go
func addHit(hits map[string]map[string]int, path, country string) {
    if hits[path] == nil {
        hits[path] = make(map[string]int)
    }
    hits[path][country]++
}
```

аккуратный вариант — struct key:

```go
type HitKey struct {
    Path    string
    Country string
}

hits := make(map[HitKey]int)

hits[HitKey{Path: "/blog", Country: "ru"}]++
```

Код проще, меньше проверок, меньше вложенности.

подход используют для составных индексов: пользователь + день, путь + страна, сервис + статус, товар + склад.

### map как set
В Go нет встроенного типа set, его сделать через map.

через bool:

```go
seen := make(map[string]bool)

seen["go"] = true

if seen["go"] {
    fmt.Println("already seen")
}
```

Важный только ключи, значения не используются.

- Список (можно дубли).
- Map like Set (only unique keys). Ключи в мап уникальны по определению

```go
langs := []string{"go", "python", "go", "java"}

// Проверяем наличие
found := false
for _, v := range langs {
    if v == "go" {
        found = true
        break
    }
}


langs := map[string]struct{}{}
langs["go"] = struct{}{}
langs["python"] = struct{}{}
langs["java"] = struct{}{}

// Прверяем наличие
_, found := langs["go"]
if found {
    // есть
}
```

struct{} занимает 0 байт - экономит память
Идеально для "проверки на наличие" и храение уникальных элементов.


через пустую структуру:

```go
seen := make(map[string]struct{})

seen["go"] = struct{}{}

if _, ok := seen["go"]; ok {
    fmt.Println("already seen")
}
```

struct{}{} не занимает памяти под значение, для больших set часто используют именно map[T]struct{}.

### map со slice (группировка) в значении
map[string][]T.

Используем map, где ключи - группа, а значение - slice элементов.

сгруппируем пользователей по городу (ключ):

```go
type User struct {
    Name string
    City string
}

users := []User{
    {Name: "Niyaz", City: "Kazan"},
    {Name: "Mark", City: "Moscow"},
    {Name: "Ilya", City: "Kazan"},
}

// Группировка:
byCity := make(map[string][]User)

for _, user := range users {
    byCity[user.City] = append(byCity[user.City], user)
}

// groups будут:
// "Kazan": [{Niyaz} {Ilya}]
// "Moscow": [{Mark}]
```

- Группировка объектов по полю (категория, статус, город)
- индексация данных
- быстрый доступ ко всех элемента группы по ключу

Мап не сохраняет порядок ключей. Если нужен порядок - сортировать ключи при обходе.

не проверять, есть ли уже ключ user.City. Если ключа нет, byCity[user.City] вернёт nil slice, а append к nil slice работает.

golang map values: как получить все значения map
В Go нет встроенной функции values(m), как в некоторых языках. Значения собирают вручную.

```go
m := map[string]int{
    "a": 1,
    "b": 2,
}

values := make([]int, 0, len(m))
for _, v := range m {
    values = append(values, v)
}

fmt.Println(values)
```

Порядок значений случайным, порядок обхода map не гарантирован.

Если нужен стабильный порядок, сначала собери и отсортируй ключи.

### golang map to slice: как превратить map в slice
map превращают в slice для сортировки, вывода или передачи дальше.

получить отсортированный список ключей:

```go
m := map[string]int{
    "b": 2,
    "a": 1,
    "c": 3,
}

keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}

sort.Strings(keys)

for _, k := range keys {
    fmt.Println(k, m[k])
}
```

собрать slice структуру:

```go
type Pair struct {
    Key   string
    Value int
}

pairs := make([]Pair, 0, len(m))
for k, v := range m {
    pairs = append(pairs, Pair{Key: k, Value: v})
}
```

### Порядок range по map не гарантирован
range по map не обязан возвращать ключи в том порядке, в котором ты их добавлял.

```go
m := map[string]int{
    "a": 1,
    "b": 2,
    "c": 3,
}

for k, v := range m {
    fmt.Println(k, v)
}
// Каждый запуск программы может вернуть разный порядок элементов
```

Порядок может отличаться между запусками и даже между разными обходами.

Не писать код, который зависит от порядка map.
порядок нужен - отдельный slice ключей и сортировку.

- собираем ключи (в произвольном порядке)
- сортируем
- проходим в нужном порядке

```go
keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}

sort.Strings(keys)

for _, k := range keys {
    fmt.Println(k, m[k])
}
```

важно и для тестов. Если тест сравнивает вывод map как строку, он может случайно падать.

### Map передаётся в функцию

Map называют reference type. значение map содержит ссылку на внутреннюю структуру runtime.

Если передать map в функцию и изменить элемент, изменение видно снаружи:

```go
func update(m map[string]int) {
    m["go"] = 10
}

func main() {
    m := map[string]int{"go": 1}
    update(m)
    fmt.Println(m["go"]) // 10
}
```

если внутри функции присвоить параметру новую map, внешняя переменная не изменится:

```go
func replace(m map[string]int) {
    m = map[string]int{"go": 100}
}

func main() {
    m := map[string]int{"go": 1}
    replace(m)
    fmt.Println(m["go"]) // 1
}
```

В Go всё передаётся по значению. значение map внутри содержит ссылку на общую внутреннюю структуру.

### Как скопировать map
присваивание не копирует данные:

```go
m1 := map[string]int{"a": 1}
m2 := m1

m2["a"] = 100
fmt.Println(m1["a"]) // 100
m1 и m2 смотрят на одну и ту же map.
```

копия - пройтись циклом:

```go
func cloneMap(src map[string]int) map[string]int {
    dst := make(map[string]int, len(src))
    for k, v := range src {
        dst[k] = v
    }
    return dst
}
```

Если значения — slice, map или указатели - поверхностная копия.

```go
src := map[string][]int{
    "a": {1, 2, 3},
}

dst := make(map[string][]int, len(src))
for k, v := range src {
    dst[k] = v
}

dst["a"][0] = 100
fmt.Println(src["a"][0]) // 100
```

полностью скопировать map[string][]int, копировать ещё и slice:

```go
dst := make(map[string][]int, len(src))
for k, v := range src {
    copied := make([]int, len(v))
    copy(copied, v)
    dst[k] = copied
}
```

### скопировать map slice interface.

Если в значениях лежат interface{}, структура копирования зависит от реального типа внутри интерфейса. Универсального безопасного deep copy в Go нет без рефлексии или ручной логики под конкретные типы.

Map можно сравнивать только с nil.

```go
var m map[string]int
fmt.Println(m == nil) // true
Так нельзя:

m1 := map[string]int{"a": 1}
m2 := map[string]int{"a": 1}

fmt.Println(m1 == m2) // compile error
```

Для сравнения содержимого:

```go
fmt.Println(reflect.DeepEqual(m1, m2))
```

в production-коде лучше написать явное сравнение. Так понятнее, быстрее и легче контролировать нюансы.

```go
func equalMaps(a, b map[string]int) bool {
    if len(a) != len(b) {
        return false
    }

    for k, av := range a {
        bv, ok := b[k]
        if !ok || av != bv {
            return false
        }
    }

    return true
}

v, ok := m["pear"]
// "pear" -> nil, false при отсутствии значения по ключу
```

### нельзя взять адрес значения map

```go
m := map[string]int{"a": 1}
p := &m["a"] // invalid operation
```

Элементы внутри map могут переезжать при росте. Если бы Go разрешил взять адрес значения, этот указатель мог бы стать невалидным.

Если нужен указатель, храни указатели как значения:

```go
type User struct {
    Name string
}

users := map[int]*User{
    1: {Name: "Niyaz"},
}

users[1].Name = "Niyaz Updated"
```

Либо достань значение, измени и запиши обратно:

```go
m := map[string]User{
    "a": {Name: "old"},
}

u := m["a"]
u.Name = "new"
m["a"] = u
```

### Map внутри struct

ошибка — структура с map-полем без конструктора.

```go
type Cache struct {
    items map[string]string
}

var c Cache
c.items["a"] = "b" // panic
```

Поле items равно nil, zero value для map — nil.

```go
func NewCache() *Cache {
    return &Cache{
        items: make(map[string]string),
    }
}
```

Или лениво инициализировать перед записью:

```go
func (c *Cache) Set(k, v string) {
    if c.items == nil {
        c.items = make(map[string]string)
    }
    c.items[k] = v
}
```

Если структура с map должна быть готова к использованию после var c Cache, нужно предусмотреть такую инициализацию в методах.

До Go 1.24 реализация map строилась вокруг buckets.

map хранит заголовок hmap
внутри есть количество элементов
есть указатель на массив buckets
каждый bucket хранит до 8 пар ключ-значение
если bucket переполняется, появляются overflow buckets
При доступе по ключу Go считает hash ключа. Часть бит используется, чтобы выбрать bucket. Другая часть помогает быстро отсеивать неподходящие слоты внутри bucket.

Для ускорения tophash: короткий фрагмент хеша, который хранится рядом со слотами. Go сравнивает tophash, и только если он совпал, сравнивает полный ключ.

Это быстрее, чем каждый раз сравнивать строки или структуры полностью.

Схема чтения:
посчитать hash ключа
найти bucket
пройти по слотам bucket
сравнить tophash
при совпадении сравнить ключ полностью
если не нашли, идти в overflow bucket
если нигде нет — вернуть zero value
Снаружи выглядит как m[key], но внутри происходит много работы.

#### Как растёт map

Map растёт, когда ей становится тесно.

Причины роста:
слишком высокий load factor
слишком много overflow buckets

До роста (N buckets):
keys -> hash-func -> buckets (N)
-> Рост + Rehash ->
После роста (2N buckets):
keys -> hash-func -> buckets (2N)

При добавлении элементов в map, заполняем бакеты, Если элементов становится много (достигаем порого заполнения), Go выделяет новый массив buckets (x2) и происходит Rehash: все элементы раскидываются заново.
Элементы перераспределяются по новым бакетам.
Колизий меньше, поиск быстрее.


В старой реализации рост был инкрементальным: map не переносила все элементы сразу, а постепенно эвакуировала buckets во время последующих операций.

чтобы не получить большую паузу на переносе данных.

заранее знаешь примерный размер map, передавай hint.

```go
m := make(map[string]int, len(items))
```

keys ->
hash-func(keys) ->
buckets (определяем индекс бакета). key-val pair store in bucket ->
overflow-buckets (цепочка) используется при переполнении.

- Bucket - 8 ячеек. Хранит до 8 пар ключ-значение
- Overflow-bucket - Используется при переполнении бакета; связывается списком

На больших объёмах снизить количество перераспределений и ускорить заполнение.

### Что изменилось в map в Go 1.24

В Go 1.24 реализация map внутри рантайма была переработана и перешла к подходу на базе Swiss tables.

По-прежнему:
range не гарантирует порядок
nil map можно читать, но нельзя писать
map не безопасна для конкурентной записи
ключ должен быть comparable
нельзя взять адрес m[key]

Изменения внутри направлены на производительность: более компактное хранение, меньше лишних переходов по памяти, быстрее lookup на больших map.

Если ты пишешь обычный код, специально ничего менять не нужно. Но если у тебя hot path, большие кеши, индексы или map на сотни тысяч элементов, после апгрейда Go есть смысл перепрогнать бенчмарки.

если ты анализируешь pprof и завязан на внутренние имена runtime-функций, после новых версий Go профили могут выглядеть иначе.

### Map и конкурентность: почему concurrent map writes падает
map не thread-safe.

Такой код опасен:

```go
m := make(map[string]int)

for i := 0; i < 10; i++ {
    go func(i int) {
        m[fmt.Sprint(i)] = i
    }(i)
}
```

При конкурентной записи можно получить:

### fatal error: concurrent map writes

Одновременные Чтение/запись или запись/запись в map небезопасны - panic.

Без синхронизации (ошибка):

```go
Goroutine 1   }
m["a"] = 1    }
Goroutine 2   }  m -> runtime error: concurrent map writes
m["b"] = 2    } {}
Goroutine 3   }
m["c"] = 3    }
```

С синхронизация (правильно):
защищать map через mutex.

```go
Goroutine 1   }
m["a"] = 1    }
Goroutine 2   } sync.Mutex  } m
m["b"] = 2    }             } {}
Goroutine 3   }
m["c"] = 3    }
```

lock() -> запись в map -> unlock() -> следующая gorutine

Доступ к map происходит по очереди - безопасно.

```go
type SafeCounter struct {
    mu sync.RWMutex
    m  map[string]int
}

func NewSafeCounter() *SafeCounter {
    return &SafeCounter{
        m: make(map[string]int),
    }
}

func (c *SafeCounter) Inc(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.m[key]++
}

func (c *SafeCounter) Get(key string) int {
    c.mu.RLock()
    defer c.mu.RUnlock()

    return c.m[key]
}
```

Для частых чтений - RWMutex. Позволяет нескольким goroutines читать одновременно, но запись идёт эксклюзивно.

golang sync map: когда использовать sync.Map
В Go есть sync.Map, но это не замена обычной map на каждый день.

полезна в специфичных сценариях:

много goroutines читают данные
записи редкие
ключи живут долго
кеш постепенно наполняется и потом в основном читается
разные goroutines работают с разными ключами

```go
var cache sync.Map

cache.Store("go", 1)

value, ok := cache.Load("go")
if ok {
    fmt.Println(value)
}

cache.Delete("go")
```

Минусы sync.Map:
теряется типобезопасность, значения имеют тип any
код становится менее очевидным
не всегда быстрее обычной map с mutex
сложнее контролировать инварианты

Для большинства случаев в бизнес-логике лучше обычная map + sync.RWMutex.

sync.Map, когда понимаешь профиль нагрузки и можешь объяснить, почему обычной map с mutex недостаточно.

map[string]interface{} и map[string]any

```go
var data map[string]interface{}
```

или с Go 1.18:

```go
var data map[string]any
```

any — это alias для interface{}.

Такой тип используют для динамического JSON:

var payload map[string]any
err := json.Unmarshal(body, &payload)

злоупотреблять этим не стоит. теряешь типы и начинаешь проверять всё руками:

```go
name, ok := payload["name"].(string)
if !ok {
    return errors.New("name must be string")
}
```

Если структура данных известна, лучше описать struct.

```go
type CreateUserRequest struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}
```

map[string]any удобна на границах системы, где данные правда динамические. Внутри бизнес-логики она часто превращается в источник ошибок.

golang strings map: map для строк и rune
обработку строк через map.

посчитать символы:

```go
s := "golang"
counts := make(map[rune]int)

for _, r := range s {
    counts[r]++
}

fmt.Println(counts)
```

использовать rune, а не byte, если строка может содержать кириллицу или другие unicode-символы.

```go
s := "привет"
for _, r := range s {
    fmt.Println(string(r))
}
```

Map подходит для задач на строки: частоты, уникальные символы, индексы, группировки, анаграммы.

группировки слов по отсортированным буквам:

```go
func sortString(s string) string {
    r := []rune(s)
    sort.Slice(r, func(i, j int) bool {
        return r[i] < r[j]
    })
    return string(r)
}

func groupAnagrams(words []string) map[string][]string {
    groups := make(map[string][]string)

    for _, word := range words {
        key := sortString(word)
        groups[key] = append(groups[key], word)
    }

    return groups
}
```

### Map vs struct
Map и struct решают разные задачи.

Struct лучше, когда набор полей известен:

```go
type User struct {
    ID   int
    Name string
    Age  int
}
```

Map лучше, когда ключи динамические:

```go
settings := map[string]string{
    "theme": "dark",
    "lang":  "ru",
}
```

Не использовать map вместо struct только потому, что так быстрее набросать.

```go
user := map[string]any{
    "id":   1,
    "name": "Niyaz",
    "age":  30,
}
```

Если это доменная модель, лучше struct. Компилятор будет помогать, IDE будет подсказывать, код будет проще читать.

### Map vs slice
Slice хорош, когда важен порядок и доступ по индексу.

Map хороша, когда важен быстрый доступ по ключу.

есть список пользователей, и нужно часто искать по ID.

Через slice:

```go
func findUser(users []User, id int) (User, bool) {
    for _, user := range users {
        if user.ID == id {
            return user, true
        }
    }
    return User{}, false
}
```

Это O(n).

Через map:

```go
usersByID := make(map[int]User)
for _, user := range users {
    usersByID[user.ID] = user
}

user, ok := usersByID[42]
```

Поиск в среднем O(1).

Но map не сохраняет порядок. Если нужен и порядок, и быстрый поиск, часто используют обе структуры: slice для порядка, map для индекса.


Создать map:
m := make(map[string]int)

Создать с начальными значениями:

m := map[string]int{"a": 1, "b": 2}

Создать с hint:

m := make(map[string]int, 1000)

Добавить или обновить:

m["a"] = 10

Получить:

v := m["a"]

Проверить наличие ключа:

v, ok := m["a"]

Удалить:

delete(m, "a")

Длина:

len(m)

Обход:

for k, v := range m {
    fmt.Println(k, v)
}

Собрать ключи:

keys := make([]string, 0, len(m))
for k := range m {
    keys = append(keys, k)
}

Скопировать map:

dst := make(map[string]int, len(src))
for k, v := range src {
    dst[k] = v
}

Защитить map от конкурентного доступа:

type SafeMap struct {
    mu sync.RWMutex
    m  map[string]int
}


Запись в nil map
```go
var m map[string]int
m["a"] = 1 // panic

m := make(map[string]int)
```

Ожидание стабильного порядка range

```go
for k := range m {
    fmt.Println(k)
}
```

Порядок не гарантирован. Нужен порядок — сортируй ключи.

Конкурентная запись без mutex

```go
go func() { m["a"] = 1 }()
go func() { m["b"] = 2 }()
```

Нужен sync.Mutex, sync.RWMutex или sync.Map.

присваивание вместо копии
m2 := m1
Это не копия данных. Это ещё одна ссылка на ту же map.

Использование map[string]any вместо struct
Если структура известна заранее, используй struct. Map с any оставь для динамических данных.

Попытка взять адрес элемента
&m["a"] // нельзя
Храни указатели в map или доставай значение, меняй и записывай обратно.



Почему slice нельзя использовать как ключ?
Почему нельзя взять адрес m[key]?
Что будет при concurrent map writes?
Как получить keys или values из map?


nil map можно читать, но нельзя писать
ключ должен быть comparable
порядок range не гарантирован
map нельзя безопасно писать из нескольких goroutines без синхронизации
присваивание не копирует map
для больших map полезен hint в make
sync.Map нужен не всегда
struct key часто лучше вложенных map
после Go 1.24 внутренняя реализация изменилась, но внешнее поведение осталось прежним


---

### стоит задача реализовать тип map
(исходный код go/src/runtime/map.go версии 1.18)

map - стуктура данных, умеет выполнять:
- Insert(key)
- Remove(key)
- LookUp(key) - поиск элемента

Операции должны выполняться в среднем за константное время - скорость их выполнения не должна зависить от кол-ва имеющихся данных.

- Простая реализация, через перебор

```go
type entry struct {
    key string
    value int
}

type simpleMap []entry

func lookUp(m simpleMap, key string) int { // O(n) - линейное время - скорость её работы зависит от количество элементов, и зависит линейно. Медленная
    for _, e := range m {
        if e.key == key {
            return e.value
        }
    }

    return 0
}
```

- Как сделать лучше? Разбить данные на группы с фиксированным размером - buckets. Теперь нужно при поиске по ключу перебрать значения в конкретном бакете, а не во всей выборке.

Условие: 4 человека в каждом бакете. Если данных накапливает много, добавляем кол-во бакетов - разбиваем на более мелкие группы; всё ещё будет 4 чел. в каждом бакете.
Количество элементов перебираемых при каждом поиске фиксированно - O(1), константно и не зависит от количества элементов.

Если хранить не имена людей, а ссылки на сайты - все попадут в один бакет H-N (начинаются на одну букву), такой бакет бесполезен - снова O(n) линейное время поиска.

- Идея бакетов понравилась, но чтобы она работала, нужно придумать равномерный способ распределения по ним. В этом поможет Хэш-функция - преобразование, применяемое к ключу и на выходе дающее номер бакета.

bucket = hash(key)

Хэш-функция соответствовать требованиям:
- равномерность - все записи равномерна распределены по бакетам
- быстрота - O(1)
- детерминированность - для того же ключа возвращять тот же номер бакета
- криптоустойчивость - не должна позволять злоумышленнику подобрать ключи так, чтобы все данные попали в один бакет (случай со ссылками).
Чем сложнее Хэш-функция, тем сложнее подобрать ключи, тем безопаснее программа.

buckets + hash-func = hash-table

```go
v = m[k]
// Скомпилируется в:
v = runtime.lookup(m, k) // пакет runtime
// Сигнатура:
func<K,V> lookup(m map[K]V, k K) V
```

Сигнатура говорит о том, что нужны Дженерики - у ключа и у значения могут быть разные типы данных, заранее не знаем какой тип получим.

Но в реализации map Generics или interface не используются.
Как обошлись без дженериков и интерфейсов, в случае когда функция принимает на вход данные неопределённого типа?

- все операции выполняются с помощью unsafe.Pointers. Он может указывать на что-угодно, указываемая ячейка может относится к любому типу.
- понять что там лежит и как с этим работать. Нужна для работы Мета-информация о типе хранится в type descriptor - структура хранящая необходимую инфу.
type descriptor предоставляет операции (и инфу о них) hash, equal, copy.
Чтобы работать со значением, нужно понимать как взять от него hash-func, она может отличаться у разных типов; как сравнивать значения типа; как копировать.

```go
type _type struct {
    size uinptr // размер значения
    // Функции:
    equal func(unsafe.Pointer, unsafe.Pointer) bool
    hash func(unsafe.Pointer, uinptr) uinptr
    ...
}

type mapType struct {
    // Инфа о key и val с которыми работает map этого типа
    key *_type
    value *_type
    ...
}
```

В каждой map всегда определён дискриптор типа и для ключа и для значения.

uintptr — это встроенный беззнаковый целочисленный тип данных в Go, размер которого достаточен для хранения любого адреса в памяти (32 бита на 32-битных системах и 64 бита на 64-битных).

```go
type maptype strutct {
    typ _type
    key *_type
    elem *_type
    bucket *_type

    // func for hashing keys (ptr to key, seed) -> hash
    hasher func(unsafe.Pointer, uintptr) uintptr
    keysize uint8
    elemsize uint8
    bucketsize uint16
    flags uint32
}

// Дескриптор типа:
type _type struct {
    size uintptr
    ptrdata uintptr
    hash uint32
    tflag tflag
    align uint8
    fieldAlign uint8
    kind uint8

    equal func(unsafe.Pointer, unsafe.Pointer) bool

    gcdata *byte
    str nameOff
    ptrToThis typeOff
}
```

Учитывая полученную инфу, как будет выглядеть компиляция:

```go
v = m[k]
```

Внутри map работаем только с unsafe.Pointer. Ключ скомпилурется в:

```go
pk := unsafe.Pointer(&k) // укаазетль на ключ конвертируем в unsafe.Pointer

func lookup(t *mapType, m *mapHeader, k unsafe.Pointer) unsafe.Pointer

pv := runtime.lookup(typeOf(m), m, pk) // получаем указатель

v = *(*V)pv // приводим unsafe.Pointer к указателю на нужным тип данных, затем берём его значение - разименование
```

Аналогичные преобразование происходят с другими операциями (вставка, удаление)

```go
v := m["k"] ->
func mapaccess1(t *maptype, h *hmap, k unsafe.Pointer) unsafe.Pointer // получение, поиск значения (lookup)

v, ok := m["k"] ->
func mapaccess2(t *maptype, h *hmap, k unsafe.Pointer) (unsafe.Pointer, bool) // флаг, что в map что-то хранилось по такому ключу
```

Для двух этих операций получения значения, под капотам отдельные функции.

```go
m["k"] = 9001 ->
func mapassign(t *maptype, h *hmap, k unsafe.Pointer) unsafe.Pointer // сохранение значения

delete(m, "k") ->
func mapdelete(t *maptype, h *hmap, k unsafe.Pointer)
```

Map в Go состоит из 2 частей:
1) Header: хранит общую инфу про map
```go
[ - Map -
  [ Size ] - размер, кол-во элементов в map
  [ Log(bickets count) ] - кол-во бакетов, хранящиеся в виде логорифма. 1) Логорифм позволяет хранить более маленькое число - экономи на памяти. 2) Ускоряет побитовые операции, которые проводим с этим параметром.
  [ *Buckets ] - указаетль на вторую часть map - список бакетов
  [ Hash seed ] - позволяет выполнить условие безопастности, котрое предъявляли map ранее. Усложняет подбор ключей, чтобы заполнить одни бакеты больше чем другие.
]
```

3) Список бакетов
```go
| LOB Hash | LOB Hash | LOB Hash |
| Bucket   | Bucket   | Bucket   |
```

Low oreder bits - соотвествует каждому бакету. Помогают искать бакеты из предоставленной хэш-функции.

Low oreder bits (LOB)

```go
Hash(key) = 5461
```

к ключу применяем хэш-функцию и на выходе получаем число.
число очень большое, а бакетов например всего 4 шт.
Как сопоставить это число бакету?

```go
5461 % 4 = 1 // номер бакета
```

Для ускорения вычислений операция % выполняет побитово.

```go
Hash(key) = 1010101010101 // приводим число к двоичному виду
```

Потребуется логорифм от количества бакетов из заголовка map.

```go
Log_2(buckets) // log по основанию 2.т.е.:
2^n = buckets
2^2 = 4 // кол-во бакетов
```

Остатку от деления будут соответствовать 2 бита младшего порядка

```go
10101010101 01
```

Если кол-во бакето = 8, то Log был бы = 3

```go
2^3 = 8
```

Тогда для получения остатка от деления, понадобилось не 2, а 3 младших бита

```go
LOB(Hash) = 01 // число полученное от остатка от деления
```

#### Структура бакета

```go
0    1    2    3    4    5    6    7
HOB  HOB  HOB  HOB  HOB  empty     empty
Hash Hash Hash Hash Hash      empty

Key                 Value
Key                 Value
Key                 Value
Key                 Value
          ...
```

8 слотов для старших битов хэша. Процедура их получения эквивалента младшим битам.
Суть этих значений - быстро проверить наличие ключа в текущем бакете. Вместа того чтобы сразу перебирать все ключи и сравнивать с искомым, сначала пройдёмся по этим слотам, это сравнение будет быстрее.

Если соотвествия найти не удалось, значит ключа точно нет в этом бакете, и соответственно в текущей map (После того как уже по % найдён нужный бакет, если значение есть в map, то оно в нём).
Если же подходящий слот нашёлся - полноценно сравниваем каждый ключ - операция более тяжеловесная.

Кол-во слотов = 8, в каждом бакете может хранится не более 8 значений - это правило.

Реальный вид бакета:

```go
0    1    2    3    4    5    6    7
HOB  HOB  HOB  HOB  HOB  empty     empty
Hash Hash Hash Hash Hash      empty

K K K K K [] [] [] V V V V V [] [] []
```

Ключи и значения хранятся в виде обычного списка. Пустые слоты [] если записей < 8.
Порядок расположения (ключи скопом в начале, значения в конце) преднамеренный разработчиками.

Порядок связан с выравниванием типов (type alignment) - для экономии памяти.

Загловок map в исходном кода Go

```go
type hmap struct {
    count int // кол-во всех элементов
    flags uint8
    // кол-во всех бакетов:
    B uint8  // log_2 of # of buckets (can hold up to loadFactor * 2^B items)
    noverflow uint16
    hash0 uint32 // hash seed

    buckets unsafe.Pointer // ссылка на список самих бакетов
    oldbuckets unsafe.Pointer
    nevacuate uintptr

    extra *mapextra
}
```

Основной сценарий func mapaccess1 (как работает поиск значений в map по ключу):

```go
// lookup (псевдоним для урока) - ищет значения в map:
func mapaccess1(t *maptype, h *hmap, key unsafe.Pointer) unsafe.Pointer {
    if raceenabled && h != nil { // состояние гонки
        callerpc := getcallerpc()
        pc := abi.FucnPCABIInternal(mapaccess1)
        racereadpc(unsafe.Pointer(h), callerpc, pc)
        raceReadObjectPC(t.key, key, callerpc, pc)
    }
    if msanenabled && h != nil {
        msanread(key, t.key.size)
    }
    if asanenabled && h != nil {
        asanread(key, t.key.size)
    }
    // Начнём разбор отсюда отсюда
    if h == nil || h.count { // если map пуста h(заголовок)
        if t.hashMightPanic() {
            t.hasher(key, 0)
        }
        return unsafe.Pointer(&zeroVal[0]) // сразу прерываем выполнение функции
    }
    if h.flags&hashWriting != 0 {
        throw("concurrent map read and map write")
    }
    hash := t.hasher(key, uintptr(h.hash0)) // получение хэша от переданного хэша. функция hasher из типа mapType
    m := bucketMask(h.B) // функция для получения маски, вычисляющей LOB

    // получили указатель на ячуйку в памяти - 1232 (просто число), оно соответ. первому бакету из набора (с номером 0). Чтобы получить доступ к след. бакету: перепрыгнуть от начала текущего бакета 0[........] в конец 0[........]1[........]
    // t.bucketsize - [........]
    // hash&m - 0, 1, 2... номера бакетов, полученные через %
    // Знаем через сколько бакетов нужно перепрыгнуть и какой у них размер.
    b := (*bmap)(add(h.buckets, (hash&m)*uintptr(t.bucketsize))) // аналог, эмуляция ссылочной арифметики: получаем ссылку на начало массива бакетов h.buckets. применяем битовую маску &m для получения остатка от hash (lower bits hash). умножаем на размер бакета t.bucketsize.
    if c := h.oldbuckets; c != nil {
        if !h.sameSizeGrow() {
            m >>= 1
        }
        oldb := (*bmap)(add(c, (hash&m)*uintptr(t.bucketsize)))
        if !evacuated(oldb) {
            b = oldb
        }
    }
    top := tophash(hash) // High order bits (HOB) - старшие биты хэша. Помогают быстро проверить наличие ключа в бакете
  bucketloop:
    for ; b != nil; b = b.overflow(t) {
        for i := unitptr(0); i < bucketCnt; i++ { // перебор всех записей в бакете
            if b.tophash[i] != top { // сначала сравнивается HOB каждого из значений. Если соответ. не найдено - пропускаем итерацию
                if b.tophash[i] == emptyRest {
                    break bucketloop
                }
                continue
            }
            // Если значение найдено:
            k := add(unsafe.Pointer(b), dataOffest+i*uintptr(t.keysize)) // вычисляем адрес в памяти, который соответствует нашему ключу. получили ключ
            if t.indirectkey() {
                k = *((*unsafe.Pointer)(k))
            }
            if t.key.equal(key, k) { // сравниваем ключ, соответствующий текущей записи с ключём, переданным в функцию. функция equal хранится в дескрипторе типа этого хэша
                // если сравнение успешно, выполняется таже самая "ссылочная арифметика", помогает получить значение, соответствующее искомому ключу.
                e := add(unsafe.Pointer(b), dataOffest+bucketCnt*uintptr(t.keysize)+i*uintptr(t.elemsize))
                if t.inirectelem() {
                    e = *((*unsafe.Pointer)(e))
                }
                return e // возвращаем это значение
            }
        }
    }
    return unsafe.Pointer(&zeroVal[0]) // если ничего не нашли - в бакете ничего нету. возвращаем zero value
}
```

uintptr(t.bucketsize) - значение размера бакета, просто приведённое к типу uintptr (приведение типов, как int(x)).
В Go выражение uintptr(x) работает в двух случаях:
1. Если x — это указатель (unsafe.Pointer), получаем адрес.
2. Если x — обычное число (uint16, как в исходниках runtime/map.go у t.bucketsize), меняем его тип на uintptr, чтобы дальше использовать в адресной арифметике. Значение остаётся тем же.

Не затронутое в func mapaccess1 выше либо относится к конкурентному доступу, либо к операциями переполнения (описано ниже).

#### bucketMask

```go
// return 1<<b - 1, optimized for code generation.
func bucketMask(b uint8) uintptr {
    return bucketShift(b) - 1
}
```

сдвиг 1 на степень 2 (тот самый log). суть этой операции:
например кол-во бакетов = 4, log(4) = 2 = b. 1 в двоичном виде 000001 << 2 = 000100. 000100 - 1 = 000011. получили битовую маску.
Маски нужны, чтобы получать кусочек от двоичного числа. есть число соответ. хэш-функции 10101010110, хотим получить из него последние 2 бита.
Чтобы это сделать воспользуемся битовой маской у которой все разряды = 0, кроме тех, которые мы хотим получить. Если выполнить операцию:
10101010110
AND
000011
на выходе получим 2 последних бита изначального числа (1 AND X всегда = X, где X = 0/1)

#### add

```go
func add(p unsafe.Pointer, x uintptr) unsafe.Pointer {
    return unsafe.Pointer(uintptr(p) + x)
}
```

ссылочной арифметике в Go нет.
преобразуем unsafe.Pointer в тип uintptr (обычное число), прибавляем к нему необходимый сдвиг, возвращяем снова в unsafe.Pointer

#### tophash

```go
func tophash(hash uintptr) uint8 {
    top := uint8(hash >> (goarch.PtrSize*8 - 8)) // Получаем 8 старших битов хэша
    if top < minTopHash {
        top += minTopHash
    }
    return top
}
```

### Переполнение бакета

В каждом бакете хранится не больше 8 значений.

```go
0    1    2    3    4    5    6    7
HOB  HOB  HOB  HOB  HOB  HOB  HOB  HOB
Hash Hash Hash Hash Hash Hash Hash Hash
K K K K K K K K      V V V V V V V V
             overflow
```

Если возникла ситуация, что в бакет нужно положить 9 значение: создаётся новый пустой бакет и ссылка на него сохраняется в изначальном бакете. 9 значений сохраняется в новом бакете.

За это отвечает пропущенные func mapaccess1 блоки кода.

overflow бакета не желателен - вычисляния становятся медленными.
Идея, что размер бакета всегда фиксирован и за счёт этого
достигаем O(1) константной скорости выполнения всех операций.
Если бакеты резиновые, то операции уже будут не очень константные. В крайнем случае (все данные попали в один бакет) - получаем простой обход, а это линейное время O(n)

С проблемой переполнения связан особый способ роста map.
Например слайс растёт в тот момент, когда полностью переполнен - добавление элемента, который уже не влазиет - становиться тригером для выделения памяти под новый slice. С mapми не так.
Если забивать map до отказа, будет всё больше переполняемых бакетов (распределение не до конца равномерное), операции будут медленными.


В какой же момент будет выделена память под новую map?
Если loadFactor (степень заполнения map) будет слишком большая, то мы получаем слишком много переполненных бакетов. Если фактор будет маленьким, то переполненных бакетов будет меньше, но будем тратить лишнюю память.
Параметры зависящие от loadFactor:

```
- %overflow   = percentage of buckets which have an overflow bucket
- bytes/entry = ooverhead bytes used per key/elem pair
- hitprobe    = # of entries to check when looking up a present key
- missprobe   = # of entries to check when looking up an absent key
```

Для создания тригера для роста map выбрана строка:

```go
...
loadFactor  %overflow   bytes/entry    hitprobe    missprobe
6.50        20.90       10.79          4.25        6.50
...
```

Память под new map выделяется в момент когда % заполнения всех бакетов в среднем = 6.5 (в каждом бакете в среднем лежит по 6.5 значений). В этот момент происходит эвакуация данных.

#### Эвакуация данных из бакета

Создаётся новый список бакетов ровно x2 больше пред. и данные из старых бакетов будут скопированы в новые.
Это не быстрый процесс. Память выделяется, но она не инициализурется сразу.
Если переносить данные сразу после выделения памяти, то некоторые операции внезапно начинали бы работать медленно.

Поэтому операции переноса выполняются в моменты выполнения сохранения или удаления ключей из map, то есть инкриментально.

```go
                                New Bucket
| LOB Hash | LOB Hash | LOB Hash | | LOB Hash | LOB Hash | LOB Hash |
| Bucket   | Bucket   | Bucket   | | Bucket   | Bucket   | Bucket   |
        |         |
   copy   |       | copy
            |     |
Old bucket    |   |
| LOB Hash | LOB Hash  | LOB Hash |
| Bucket   | Evacuated | Bucket   |
```

В ходе этого процесса данные равномерно распределяются по новым бакетам.
Избежали пауз в выполнени операций, но теперь они будут рабоать медленние - в момент эвакуации нужно смотреть в двух местах - в старых и новых бакетах.
Способ избежать таких проблем - выделять память под нужное кол-во элементов в map зарание.
Если заранее знаем, что в map будет 1000 записей, то так и говорим компилятору:

```go
m := make(map[int]int, 1000) // размер
```

В sliceе память аллоцируется аналогично

аллокация — процесс выделения области оперативной памяти для хранения данных (переменных, объектов, структур) (с получением адреса этого участка для дальнейшей работы) во время выполнения программы.

В случае объявления с размером, при заполнении map эвакуации не произойдёт и код будет работать быстрее.

С процессом эвакуации связано след. ограничение языка: не можем взять указатель на элемент map.

```go
el := &m[123]
```

Если берём ссылку на какой-то бакет, если произойдёт эвакуация данных, эта ссылка уже не будет актуальной, данные будут уже в другом бакете (ячейке памяти).

В какой-то моменты всё же можем получить значение на элемент map: func mapaccess1 возвращяет unsafe.Pointer (указатель) - это указатель на значение, хранящиеся в map. Фишка, что этот указатель сразу разименовывается - получается значение на которое он указывает и сам указатель удаляется. Эти действия происходят гарантированно ДО эвакуации.


Порядок обхода map всегда случайный. Сложно реализовать map в которой все ключи будут как-то упорядочены, т.к. итератор, перебирающий значения ходит по бакетам (по старым и по новым (если происходила эвакуация)).
Порядок следвоания элементов зависит от большого кол-ва факторов:
- как хэш функция использовалась
- размер map
- происходили ли эвакуации
- ...

Чтобы не привязываться к этой организации, которая ещё и может меняться при новой версии языка, разработчики:

```go
func mapiterintit(t *maptype, h *hmap, it *hiter) { // отвечает за инициализацию итератора, соверщающего обход по значениям map
    if raceenabled && h != nil {
        callerpc := getcallerpc()
        recereadpc(unsafe.Pointer(h), callerpc, abi.FuncPCABIInternal(mapiterinit))
    }

    it.t = t
    if h == nil || h.count == 0 :

    if unsafe.Sizeof(hiter{})/goarch.PtrSize != 12 {
        throw("hash_iter size incorrect")
    }

    it.h = h

    it.B = h.B
    it. buckets = h.buckets
    if t.bucket.ptrdat == 0 {
        h.createOverflow()
        it.overflow = h.extra.overflow
        it.oldoverflow = h.extra.oldoverflow
    }

    // decide where to start
    r := uintptr(fastrand()) // fastrand отвечает за решение с какого места начнётся обход map. не случайность. чётко решение разработчиков. запускают генератор случайных чисел и порядок обхода map каждый раз будет разным.
    if h.B > 31-bucketCntBits {
        r += uintptr(fastrand()) << 31
    }
    it.startBucket = r & bucketMask(h.B)
    it.offset = uint8(r >> h.B & (bucketCnt - 1))

    it.bucket = it.startBucket

    if old := h.flags; old&(iterator|oldIterator) != iterator|oldIterator {
        atomic.Or8(&h.flags, iterator|oldIterator)
    }
}
```

```go
m[1]=2
m[123]=5
m[3]=8

fmt.Println(m) // map[1:2 3:8 123:5]
```

Всегда возвращяет отсортированный список значений в map.
Ключи упорядочены по возрастанию. Количество запусков программы не меняет порядок.
map сортируется внутри самой функции Println. В её сигнатуре есть switch-case, которые если видит map - сортирует её fmtsort.Sort(f)

Сортировка классическая.

```go
key := make([]reflect.Value, 0, n)
value := make([]reflect.Value, 0, n)
```

берёт sliceы ключей и значений, сортирует slice, возвращяет результат.

Итоги:
- Зачем заранее аллоцировать под map память. Почему это будет ускорять код
- Почему порядок обхода случайный
- Как растёт map, в какой момент. Что такое эвакуация данных. Как это связано со след. пунктом
- Почему нельзя взять указатель на элемент map

map - хэш-таблица Go: пары "ключ -> значение".

- не гарантирует порядок
- может расширяться
- создаётся через make, иначе panic

```go
m := make(map[string]int)
```

Ошибки:
- var m map[string]int без make -> panice при записи
- использование вложенных map без инициализации
- append по слайсу, который используют два пакета одновременно
- изменение underlying array через другой slice


map в реальных сервисах:
- соц. сети. ключ: userID -> значение: профиль пользователя
- интернет магазин. ключ: товарID -> значение: описание товара
- система авторизации. ключ: sessionID -> значение: данные сесии


### Internals (classic/old version)

bucket - блок на 8 элементов (до 1.24)
overflow - доп. bucket при переполнении
tophash - верхний байт хэша в старой map
control byte - 7-bit отпечаток (h_2) в новой map
tombstone - маркер удалённого элемента
group of 8 - единаци хранения (новая map)

map в Go — встроенная hash table. O(1) среднее на вставку, поиск, удаление. Любой comparable тип в качестве ключа: int, string, struct без слайсов и map внутри

Под капотом массив "корзин" (buckets). Хеш-функция распределяет ключи по корзинам. Идеальная структура для случайного доступа по ключу

Что важно сразу:
- range дает разный порядок каждый раз (намеренно)
- nil-map можно читать (получишь zero value), писать — паника
- map не thread-safe, конкурентная запись = паника
- map передается по reference, под капотом указатель

С Go 1.24 (февраль 2025) реализация map переписана на Swiss tables.
Классическую версию спрашивают на собесах, разберём её ниже:

#### Структура под капотом

1) HMAP - header:
- count - of elements
- B - log2 buckets numbers (2^B buckets)
- buckets - pointer to buckets array
- oldbuckets - pointer to old array during the growth

2) BMAP (Bucket) - to 8 key-val pairs:
- tophas[8] - 8 hash bit on top for each slot
- keys[8]
- values[8]
- overflow - pointer to next bucket in chain

3) Hash-function returns 64-bit hash. From it:
- low B bit - bucket index in array
- top 8 bit - tophash for fast comparing insdie bucket

When 8 buckets sloats are full - overflow bucket is added. It turn out to Chain.

#### Get and Put

1) Get(key):
- calculate hash(key)
- low B bit -> bucket index
- top 8 bit -> required tophash
- Going by bucket slowt: compare tophash with tophash[i]
- if tophash correct - compare keys (full equlness)
- if not - go in overflow and repeat
- if come to an end of chain without required result - return zero value

2) Put(key, value):
- Same steps, finding existing key or first empty slot
- if there is not empty in bucket + overflow - allocate new overflow bucket
- if load factor > 6.5 - grow is starting

Why tophash needed:
compare 1 byte faster than 16-byte string or complex struct. Tophash - fast filter before full keys comparing.

#### Growth and Evacuation

Conditions for growth:
- Load factor > 6.5 (average bucket fill) - double grow, size doubles
- too many overflow buckets with low load factor - same-size grow, reorganisation without increase.

Why is Incrimental:
- evacuation is incrimental. By grow array isn't moving fully by 1 shot. On each operatino (Get/Put) 1-2 old buckets moving to new array
- grow on map with million elements by 1 show occures pause in tens millisec. With Incrimental - load is spread.

During the grow:
1) oldbuckets point to an old array
2) buckets - on new
3) Reading checks both, writing writes to new
When all is evacuated, oldbuckets are being released. Garbage collector takes old memory

#### Underwater stones
- range gives random order: on start range choose random start bucket. Don't write code, that rely on keys oreder
- Parallel writing - panic:
    - map aren't thread-safe. concurrent map writes -> fatal error
    - For concurent accsess: sync.RWMutes over map or sync.Map
- Nil-Map:
    - var m map[string]int - m = nil. Read/range work(zero value). Write - panic
    - Always init through make or literal
- Pointer to value is not allow:
    - &m[k] - not compilable. Bucket can move in case of grow, pointer would be invalid
    - Need pointer - store pointer itself like map values
- Size during init: make(map[K]V, hint) - reserve place for N elements. On big map applies put speed in times by absence series of grow.




### Устройство map (старая реализация)

Базовый принцип:
ключ -> хэш-функция hash() -> число (хэш) -> хэш-таблица (массив bucket'ов) | бакет/группа -> слот [key, value]

Бакет из 3 массивов:
- tophash[8]
- keys[8]
- values[8]

Алогритм:
хэш прогоняется через хэш функцию, получается число
это число указывает на бакет в хэш-таблице
внутри бакета могло находиться до 8 элементов - массив ключей, массив значений и массив маленьких кусочков хэша (top hash)
дальше по этому бакету идёт поиск и вставка.
если ключей оказалось слишком много, то создаётся overflow bucket

Хэш-функция - получает ключ и превращает его в число


key := "String"
hash := hash(key) = 1234567890
Один и тот же ключи -> всегда одинаковый хэш

Коллизия - разные ключи дают одинаковый хэш.

Как по полученному хэшу найти bucket?

bucket - коробка для хранения ключей и значений.

Чтобы понять в какой bucket положить элемент:
bucket_index = hash % 8 // 2

Остатоком от деления будет номер bucket

Формально:
index = hash & ((1<<B)-1)
число bucket'ов всегда степень двойки (2^B).

Способы борьбы с коллизиями:
1) Открытая адресация - поиск след. свободного места.
2) Цепочки (chaining) - в одной ячейке храним список с несколькими элементами.
3) Доп. хэш. Повторный прогон получившегося хэша через хэш-функцию - получается другое число.

До 1.24 использовался метод цепочек, то есть buckets.

Один bucket хранит до 8 элементов и состоит из трёх массивов:
- tophash (маленькие кусочки хэша)
- keys
- values

По tophash сначала отбирали кандидатов, потом сравнивали сами ключи.

Вставка нового элемента в map:

hash(key) -> hash -> bucket со свободным слотом / заполненный

Если в bucket есть свободный слот, помеченный пустым (в том числе после delete), он будет переиспользован

В массиве tophash записывается верхний байт хэша ключа. Используется как быстрый фильтр при поиске.

У каждого слота в bucket есть tophash - это верхний байт хэша ключа. Нужен, чтобы быстрее находить кандидатов при поиске.

Если бакет заполенен - создаётся overflow bucket и новый элемент кладётся туда.

Так в старой реализации могла появится целая цепочка bucket.
overflow bucket решают проблему переполнения. Но поиск и вставка становятся медленние, потому что нужно проходить по цепочке.

Поиск элемента:
Берём элемент, считаем хэш, находим bucket.
В bucket смотрим на массив tophash, если совпал - проверяем ключи, если нашли - возвращяем значение.
Если tophash не совпал, то пропускаем слот без проверки ключа. Может быть что tophash совпал, но ключи разные.
hash(number) -> Bucket с совпавшим tophash -> Сравнить реалиный ключ -> Overflow, если в основном не нашли - идём дальше.

Удаление элемента:
Удаление = помечаем слот пустым. Ключ и значение считаются стёртыми, но слот остаётся в bucket.
Таких дыр могло становится много, особенно в overflow bucket, это замедляло поиск - нужно обходить слоты, даже пустые.
Память занята, а пользы от неё нет.


Poct (grow) и load factor
Когда map заполнялась, Go создавал новую таблицу в 2 раза больше и перекидывал туда элементы.

Решение по росту принималось в 2 условиях:
- если в среднем в каждом bucket больше 6.5 элементов.
- если overflow-bucket примерно столько, сколько основных.

В обоих случаях Go запускал рост: создавал новую таблицу и перекидывал туда все ключи.
Для больших map была дорогостоющая операция по времени и памяти.

Копирование bucket постепенное, во время след. операций, а не сразу моментальное.

Старая таблица (8 bucket)

Средняя загрузка
> 6.5 элементов на bucket
***************
-------------------------
низкая          умеренная

Если overflow-bucket примерно столько же, сколько основных бакетов

Новая таблица (16 bucket)

Когда таблица становится слишком плотной или overflow-bucket слишком много - запускается рост и ключи пересыпаются в новую таблицу.

Проблеым старой реализации:
- Слишком много сравнений ключей. Частые проверки реальный ключей нагружает CPU и замедляют поиск.
- Overflow-bucket плохо работали с памятью. Цепочки overflow -> плохая локальность. Данные лежат далеко друг от друга - большое пропусков кеша и лишних шагов.
- Удаление оставляло мусор. Пустые/удалённые слоты копятся и ухужщшают поиск и память
- Рост x2 map имел дорогую пересыпку, нужно было перекидывать все элементы. Резкое удвоение таблицы создаёт пиковые задержки и расход памяти.

### Поэтому в 1.24 разработчики решили переписать map.

Теперь под капотом архитектура Swiss Table.
Вместо overflow bucket цепочек, данные хранятся по группам по 8 слотов (Group of 8). Каждый слот описывается control byte = h_2(7 bit отпечатка). Позволяют очень быстро отобрать кандидатов.

Внутренние устройство:
- Когда вставляем или ищем элемент Go вычисляет hash(key) - это 64-битное число.

Группы заменили цепочки overflow


- 64-битный Хэш, делится на две части = h_1 + h_2:

h1(57 бит) - выбор группы
Вибрает группу (Group of 8). Группа - набор из 8 слотов.

h2(7 бит) - быстрый фильтрфильт кандидатов
Маленький отпечаток, хранится в control bytes. Нужен, чтобы понять, есть ли такой элемент в этой группе.

В старой map, сравнивали tophash для каждого слота отдельно. Теперь Go может сравнить h2 всех 8 слотов за 1 операцию.
Если h2 совпадает хоты-бы в одном слоте, только тогда проверяется ключ.

Если группа переполнена, то переходим к следующему. Но без overflow цепочек

- Группа - основная единица хранения.

map состоит из групп, по 8 элементов каждая.

У каждой группы есть 8 контрольных байт, показывают, что находится в каждом слоте. Описывают состояние 8 слотов.
(пустой, удалённый или занятый слот)
-------------------------------------
Group of 8
-------------------------------------
Contol bytes
h2 empty h2 deleted empty h2 empty h2
-------------------------------------
Слоты (key, value)
-------------------------------------

Вместо overflow - последовательное probing по группам.

Contol bytes и слоты, находятся в одной структуре - поиск и вставка работают быстрее.
Всё что нужно попадает в хэш-процессоры.


#### Поиск элемента в новой map

1) Берём ключ userID = 42
2) Прогоняем ключ через хэш-функцию. hash(userID)
3) Получаем большое число - 64-битный хэш.
4) Делим это число на 2 части:
- h1 (57 bit) - показывает в какой блок памяти (группу) нам нужно идти
- h2 (7 bit) - маленький отпечаток, по которому Go проверяет, есть ли нужный элемент в этом слоте.
h2 -> Group of 8 (Сравнение с отпечатками (h2)).
Go сразу проверяет все 8 маленьких отпечатков.
Если хотя-бы один совпал, то Go идёт проверять ключ.

Благодаря этому поиск стал быстрее.

Большенство кандидатов отсеиваются до того как мы проверяем реальные ключи.


#### Вставка нового элемента в новой map

newUserID = 77
hash(newUserID) = большое число

Первая часть хэша - в какую группу пойдём
Вторая - маленький отпечток

Го заходит в выбранную группу и проверяет есть ли свободное место.
Ячейка может быть либо пустая, либо где раньше был удалённый элемент.

Если место есть, Go вставляет ключ и значение, а в верхний ряд записывает этот отпечаток.

Если вся группа заполнена, алгоритм просто переходит к след. группе.

#### Удаление элемента в новой map

Когда удаляем ключ - Go не стирает его полностью, а ставит туда спец. маркер - Tombstone.
Маркер нужен, чтобы map не потеряла логику поиска. Временная метка - сохраняет цепочку поиска и позволяет переиспользовать слот позже.

Если слот стал бы просто пустым, Go мог бы ошибочно считать, что такого ключа нет и перестал бы искать дальше по цепочке.

Решение помогает работать map эффективнее.


#### Рост стал локальным

В старой map рост был тоже постепенным, Go переносил элементы частями (inctemental evacuation), но со временем всё равно приходилось пересывать всю map, переносить все bickets целиком.

В новой реализации рост умнее:
map делится на под-таблицы. Когда переполняет только, одна из них - Go делит только её. Рост стал локальным, а значит стабильным (производительнсоть не падает при росте размера) и менее затратным по памяти.

Снижает нагрузку.

#### Улучшения новой map. Что стало быстрее

1) Поиск
SIMD-сравнение 8 байт -> меньше проверок ключей
Раньше по 1 слота за раз.
Теперь все 8 слотов проверяются одновременно, меньше проверок ключей.
Прирост +30-40% в операциях поиска.

1) Вставка
Равномерное распределение. Overflow-bucket исчезли, вставка стала равномерной без Overflow-цепочек и предсказуемой по времени.

1) Память и лучше кэш-локальность CPU
Контрольные байты + данные рядом -> кэш L1
Все данные группы лежат рядом. Процессор чаще попадает в кэш и операция выполняется быстрее.

1) Предсказщуемый рост без пиков


#### Сравнение

                    до 1.24             с 1.24+
Структура           Bucket+overflow     Groups(8) + Control bytes
Поиск               Tophash по слотам   Сравнение 8 отпечатков(h_2)
Удаление            Слот пустой         Tombstone
Рост                Вся таблица х2      Локальный рост
Overflow            Есть цепочки        Нет, probing по группам
Производительность  Деградирует         Стабильна
