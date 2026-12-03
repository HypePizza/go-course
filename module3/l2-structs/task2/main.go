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

func addMeasurement(log *Log, m Measurement) bool {
	if log == nil {
		return false
	}
	log.Measurements = append(log.Measurements, m)
	return true
}

func updateMeasurement(log *Log, index int, value float64) bool {
	if log == nil {
		return false
	}
	if index < 0 || index >= len(log.Measurements) {
		return false
	}
	log.Measurements[index].Value = value
	return true
}

func cloneLog(log Log) Log {
	var resLog Log
	resLog.Name = log.Name
	if log.Measurements == nil {
		return resLog
	}
	resLog.Measurements = make([]Measurement, len(log.Measurements))
	copy(resLog.Measurements, log.Measurements)
	return resLog
}

func checkAddMeasurement() {
	fmt.Println("checkAddMeasurement")
	var log Log
	log.Name = "Sensors"
	var p *Log
	fmt.Println(addMeasurement(p, Measurement{SensorID: 1, Value: 1}))
	fmt.Println(addMeasurement(&log, Measurement{}))
	fmt.Printf("addr:%p,len:%d, cap:%d\n", &log.Measurements[0], len(log.Measurements), cap(log.Measurements))
	addMeasurement(&log, Measurement{SensorID: 10, Value: 15.5})
	fmt.Printf("addr:%plen:%d, cap:%d\n", &log.Measurements[0], len(log.Measurements), cap(log.Measurements))
	addMeasurement(&log, Measurement{SensorID: 20, Value: 25.5})
	fmt.Printf("addr:%plen:%d, cap:%d\n", &log.Measurements[0], len(log.Measurements), cap(log.Measurements))
	addMeasurement(&log, Measurement{SensorID: 30, Value: 35.5})
	fmt.Printf("addr:%plen:%d, cap:%d\n", &log.Measurements[0], len(log.Measurements), cap(log.Measurements))
	fmt.Println()

}

func checkUpdateMeasurement() {
	fmt.Println("checkUpdateMeasurement")
	var log Log
	log.Name = "Sensors"
	addMeasurement(&log, Measurement{SensorID: 10, Value: 15.5})
	addMeasurement(&log, Measurement{SensorID: 20, Value: 25.5})
	addMeasurement(&log, Measurement{SensorID: 30, Value: 35.5})
	flag := updateMeasurement(&log, 0, 100)
	fmt.Printf("%v, %+v\n", flag, log)
	flag = updateMeasurement(&log, 2, 200)
	fmt.Printf("%v, %+v\n", flag, log)
	flag = updateMeasurement(&log, -1, 100)
	fmt.Printf("%v, %+v\n", flag, log)
	flag = updateMeasurement(&log, 3, 100)
	fmt.Printf("%v, %+v\n", flag, log)
	flag = updateMeasurement(nil, 0, 100)
	fmt.Printf("%v, %+v\n", flag, log)
	flag = updateMeasurement(&Log{}, 2, 200)
	fmt.Printf("%v, %+v\n", flag, log)
	fmt.Println()
}

func checkCloneLog() {
	fmt.Println("checkCloneLog")
	var log Log
	log.Name = "Sensors"
	copyLog := cloneLog(log)
	fmt.Println(copyLog.Measurements == nil)
	log.Measurements = []Measurement{}
	copyLog = cloneLog(log)
	fmt.Println(copyLog.Measurements == nil, len(copyLog.Measurements))
	addMeasurement(&log, Measurement{SensorID: 10, Value: 15.5})
	addMeasurement(&log, Measurement{SensorID: 20, Value: 25.5})
	addMeasurement(&log, Measurement{SensorID: 30, Value: 35.5})
	clone := log
	copyLog = cloneLog(log)
	fmt.Println(copyLog)
	fmt.Println(copyLog.Name)
	fmt.Printf("%p, %p\n", &copyLog.Measurements[0], &log.Measurements[0])
	log.Measurements[0].SensorID = 100
	fmt.Println(copyLog)
	copyLog.Measurements[1].SensorID = 67
	fmt.Println(log)
	fmt.Println(clone)

}

func main() {
	checkAddMeasurement()
	checkUpdateMeasurement()
	checkCloneLog()
}
