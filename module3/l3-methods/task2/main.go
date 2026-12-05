package main

import "fmt"

type Measurement struct {
	SensorID int
	Value    float64
}

type Log struct {
	Name         string
	Measurements []Measurement
}

func (l Log) Count() int {
	return len(l.Measurements)
}

func (l Log) Avarage() (float64, bool) {
	if l.Count() == 0 {
		return 0, false
	}
	var sum float64
	for index := range l.Measurements {
		sum += l.Measurements[index].Value
	}
	avg := sum / float64(l.Count())
	return avg, true
}

func (l *Log) Add(m Measurement) bool {
	if l == nil {
		return false
	}
	l.Measurements = append(l.Measurements, m)
	return true
}

func (l *Log) Update(index int, value float64) bool {
	if l == nil || index < 0 || index >= len(l.Measurements) {
		return false
	}
	l.Measurements[index].Value = value
	return true
}

func (l Log) Clone() Log {
	var res Log
	res.Name = l.Name
	if l.Measurements == nil {
		return res
	}
	res.Measurements = make([]Measurement, 0)
	for _, v := range l.Measurements {
		res.Measurements = append(res.Measurements, v)
	}
	return res
}

func main() {
	l := Log{}
	fmt.Println(l.Count())
	fmt.Println(l.Avarage())
	fmt.Println(l.Add(Measurement{SensorID: 10, Value: 100}))
	fmt.Println(l.Add(Measurement{SensorID: 11, Value: 200}))
	fmt.Println(l.Add(Measurement{SensorID: 12, Value: 300}))
	fmt.Println(l.Count())
	fmt.Println(l.Avarage())
	fmt.Println(l.Update(-4, 10))
	fmt.Println(l.Update(3, 999))
	fmt.Println(l.Update(1, 150))
	var nilLog *Log
	fmt.Println(nilLog.Add(Measurement{}))
	fmt.Println(nilLog.Update(1, 99))

	log1 := l.Clone()
	fmt.Println(log1)
	fmt.Println(l)
	log1.Update(1, 0.55)
	fmt.Println(log1)
	fmt.Println(l)

}
