package main

import "fmt"

type Measurement struct {
	SensorId int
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
	if index < 0 {
		return false
	}
	for i := range log.Measurements {
		if log.Measurements[i].SensorId == index {
			log.Measurements[i].Value = value
			return true
		}
	}
	return false
}

func cloneLog(log Log) Log {
	var resLog Log
	resLog.Name = log.Name
	for _, m := range log.Measurements {
		resLog.Measurements = append(resLog.Measurements, m)
	}
	return resLog
}

func checkSensors(log Log) {
	for _, v := range log.Measurements {
		fmt.Printf("Sensor ID:%d, Value:%.2f\n", v.SensorId, v.Value)
	}
}

func main() {
	var log Log
	log.Name = "Sensors"
	log2 := cloneLog(log)
	fmt.Println(log2.Measurements == nil)
	flag := addMeasurement(&log, Measurement{SensorId: 1, Value: 154.3})
	checkSensors(log)
	fmt.Println(flag)
	var p *Log
	flag = addMeasurement(p, Measurement{SensorId: 1, Value: 154.3})
	checkSensors(log)
	fmt.Println(flag)
	flag = updateMeasurement(&log, 1, 20.3)
	checkSensors(log)
	fmt.Println(flag)
	addMeasurement(&log, Measurement{SensorId: 2, Value: 10.55})
	addMeasurement(&log, Measurement{SensorId: 3, Value: 67.67})
	checkSensors(log)
	flag = updateMeasurement(&log, 3, 33.3)
	checkSensors(log)

}
