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

func (l Log) Average() (float64, bool) {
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
	if l == nil || index < 0 || index >= l.Count() {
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
	res.Measurements = make([]Measurement, 0, l.Count())
	for _, v := range l.Measurements {
		res.Measurements = append(res.Measurements, v)
	}
	return res
}

func main() {
	l := Log{}
	fmt.Println(l.Count())
	fmt.Println(l.Average())
	fmt.Println(l.Add(Measurement{SensorID: 10, Value: 100}))
	fmt.Println(l.Add(Measurement{SensorID: 11, Value: 200}))
	fmt.Println(l.Add(Measurement{SensorID: 12, Value: 300}))
	fmt.Println(l.Count())
	fmt.Println(l.Average())
	fmt.Println(l.Update(-4, 10))
	fmt.Println(l.Update(3, 999))
	fmt.Println(l.Update(1, 150))
	var nilLog *Log
	fmt.Println(nilLog.Add(Measurement{}))
	fmt.Println(nilLog.Update(1, 99))

	log1 := l.Clone()
	log2 := l
	fmt.Println(log1)
	fmt.Println(l)
	log1.Update(1, 0.55)
	fmt.Println(log1)
	log2.Update(1, 999)
	fmt.Println(l)
	l = Log{Name: "aboba"}
	clone := l.Clone()
	fmt.Println(clone.Measurements == nil)
	l.Measurements = []Measurement{}
	clone = l.Clone()
	fmt.Println(clone.Measurements == nil)

}
