1. Создаю переменную в цикле и возвращаю указетель на нее, а не на исходный элемент. Чтобы этого не было, нужно обращаться к элементу через индекс и возвращать указатель именно через индекс 

```go
//ОШИБКА
func (r *Registry) Find(id int) *Device {
	if r == nil || id <= 0 {
		return nil
	}
	for _,d := range r.Devices {
		if d.ID == id {
			return &d
		}
	}
	return nil
}
//ПРАВИЛЬНО
func (r *Registry) Find(id int) *Device {
	if r == nil || id <= 0 {
		return nil
	}
	for index := range r.Devices {
		if r.Devices[index].ID == id {
			return &(r.Devices[index])
		}
	}
	return nil
}
```

