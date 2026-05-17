package sources

import "strings"

// wmiInfo ข้อมูลผู้ผลิตจาก WMI
type wmiInfo struct {
	Make         string
	Manufacturer string
	Country      string
	Region       string
}

// ตาราง WMI 3 ตัวอักษร (ขยายได้เรื่อยๆ)
var wmiRegistry = map[string]wmiInfo{
	// Honda
	"MRH": {Make: "Honda", Manufacturer: "Honda Cars (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"MLH": {Make: "Honda", Manufacturer: "Honda Cars (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"PMH": {Make: "Honda", Manufacturer: "Honda Malaysia Sdn. Bhd.", Country: "Malaysia", Region: "SEA"},
	"JHM": {Make: "Honda", Manufacturer: "Honda Motor Co., Ltd.", Country: "Japan", Region: "Japan"},
	"SHH": {Make: "Honda", Manufacturer: "Honda of the U.K. Mfg., Ltd.", Country: "United Kingdom", Region: "Europe"},
	// Toyota
	"TMB": {Make: "Toyota", Manufacturer: "Toyota Motor Thailand Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"MHF": {Make: "Toyota", Manufacturer: "Toyota Motor Corporation", Country: "Japan", Region: "Japan"},
	"JTD": {Make: "Toyota", Manufacturer: "Toyota Motor Corporation", Country: "Japan", Region: "Japan"},
	"JT2": {Make: "Toyota", Manufacturer: "Toyota Motor Corporation", Country: "Japan", Region: "Japan"},
	"JTE": {Make: "Toyota", Manufacturer: "Toyota Motor Corporation", Country: "Japan", Region: "Japan"},
	// Nissan
	"MNT": {Make: "Nissan", Manufacturer: "Nissan Motor Thailand Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"JN1": {Make: "Nissan", Manufacturer: "Nissan Motor Co., Ltd.", Country: "Japan", Region: "Japan"},
	"JNB": {Make: "Nissan", Manufacturer: "Nissan Motor Co., Ltd.", Country: "Japan", Region: "Japan"},
	// Mazda
	"MM8": {Make: "Mazda", Manufacturer: "Mazda Sales (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"JM1": {Make: "Mazda", Manufacturer: "Mazda Motor Corporation", Country: "Japan", Region: "Japan"},
	"JM2": {Make: "Mazda", Manufacturer: "Mazda Motor Corporation", Country: "Japan", Region: "Japan"},
	"JM3": {Make: "Mazda", Manufacturer: "Mazda Motor Corporation", Country: "Japan", Region: "Japan"},
	"JM7": {Make: "Mazda", Manufacturer: "Mazda Motor Corporation", Country: "Japan", Region: "Japan"},
	"JM0": {Make: "Mazda", Manufacturer: "Mazda Motor Corporation", Country: "Japan", Region: "Japan"},
	"3MD": {Make: "Mazda", Manufacturer: "Mazda de Mexico Vehicle Operation", Country: "Mexico", Region: "Americas"},
	"3MV": {Make: "Mazda", Manufacturer: "Mazda de Mexico Vehicle Operation", Country: "Mexico", Region: "Americas"},
	// Mitsubishi / Suzuki / Isuzu
	"MK2": {Make: "Mitsubishi", Manufacturer: "Mitsubishi Motors (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"MA3": {Make: "Suzuki", Manufacturer: "Suzuki Motor (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	"MMB": {Make: "Mitsubishi", Manufacturer: "Mitsubishi Motors Corporation", Country: "Thailand", Region: "SEA"},
	"MP1": {Make: "Isuzu", Manufacturer: "Isuzu Motors (Thailand) Co., Ltd.", Country: "Thailand", Region: "SEA"},
	// Hyundai / Kia (Korea)
	"KMH": {Make: "Hyundai", Manufacturer: "Hyundai Motor Company", Country: "South Korea", Region: "Korea"},
	"KNA": {Make: "Kia", Manufacturer: "Kia Corporation", Country: "South Korea", Region: "Korea"},
	"KNM": {Make: "Renault Samsung", Manufacturer: "Renault Samsung Motors", Country: "South Korea", Region: "Korea"},
	// BMW / Mercedes / VW
	"WBA": {Make: "BMW", Manufacturer: "Bayerische Motoren Werke AG", Country: "Germany", Region: "Europe"},
	"WDB": {Make: "Mercedes-Benz", Manufacturer: "Mercedes-Benz AG", Country: "Germany", Region: "Europe"},
	"WVW": {Make: "Volkswagen", Manufacturer: "Volkswagen AG", Country: "Germany", Region: "Europe"},
	// US
	"1FA": {Make: "Ford", Manufacturer: "Ford Motor Company", Country: "United States", Region: "Americas"},
	"1G1": {Make: "Chevrolet", Manufacturer: "General Motors LLC", Country: "United States", Region: "Americas"},
	"1HG": {Make: "Honda", Manufacturer: "American Honda Motor Co., Inc.", Country: "United States", Region: "Americas"},
	"5YJ": {Make: "Tesla", Manufacturer: "Tesla, Inc.", Country: "United States", Region: "Americas"},
}

// รหัสแพลตฟอร์มรุ่นรถ (ตำแหน่ง VDS 4-5) ตามยี่ห้อ
var platformLineCodes = map[string]map[string]vdsHint{
	"Mazda": {
		"BP": {Model: "Mazda3", BodyStyle: "Sedan", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "4", Seats: "5"},
		"DK": {Model: "CX-30", BodyStyle: "SUV", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"DM": {Model: "CX-30", BodyStyle: "SUV", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"KF": {Model: "CX-5", BodyStyle: "SUV", EngineCC: "2488", EngineLbl: "2.5L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "AWD", Doors: "5", Seats: "5"},
		"TC": {Model: "CX-5", BodyStyle: "SUV", EngineCC: "2488", EngineLbl: "2.5L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"DJ": {Model: "CX-3", BodyStyle: "SUV", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
	},
	"Toyota": {
		"NS": {Model: "Hilux", BodyStyle: "Pickup", Fuel: "Diesel", Trans: "Manual", Drive: "4WD", Doors: "4", Seats: "5"},
		"GG": {Model: "Corolla", BodyStyle: "Sedan", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
		"AG": {Model: "Yaris", BodyStyle: "Hatchback", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "5", Seats: "5"},
	},
	"Honda": {
		"FE": {Model: "City", BodyStyle: "Sedan", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
		"GK": {Model: "Jazz", BodyStyle: "Hatchback", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "5", Seats: "5"},
		"RU": {Model: "HR-V", BodyStyle: "SUV", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "5", Seats: "5"},
		"FC": {Model: "Civic", BodyStyle: "Sedan", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
	},
}

// VDS แบบเต็ม 5 ตัว (เฉพาะรหัสที่ยืนยันแล้ว)
var exactVDSByMake = map[string]map[string]vdsHint{
	"Honda": {
		"FE165": {Model: "City", BodyStyle: "Sedan", EngineCC: "998", EngineLbl: "998 cc i-VTEC Turbo", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
		"FE168": {Model: "City", BodyStyle: "Sedan", EngineCC: "1498", EngineLbl: "1.5L i-VTEC", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
		"GK5W":  {Model: "Jazz", BodyStyle: "Hatchback", EngineCC: "1498", EngineLbl: "1.5L i-VTEC", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "5", Seats: "5"},
		"RU5W":  {Model: "HR-V", BodyStyle: "SUV", EngineCC: "1498", EngineLbl: "1.5L i-VTEC", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "5", Seats: "5"},
		"FC1W":  {Model: "Civic", BodyStyle: "Sedan", EngineCC: "1498", EngineLbl: "1.5L VTEC Turbo", Fuel: "Gasoline", Trans: "CVT", Drive: "FWD", Doors: "4", Seats: "5"},
	},
	"Mazda": {
		"TC4WL": {Model: "CX-5", BodyStyle: "SUV", EngineCC: "2488", EngineLbl: "2.5L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"KF2W7": {Model: "CX-5", BodyStyle: "SUV", EngineCC: "2488", EngineLbl: "2.5L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "AWD", Doors: "5", Seats: "5"},
		"KF2P7": {Model: "CX-5", BodyStyle: "SUV", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"BP2SA": {Model: "Mazda3", BodyStyle: "Sedan", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "4", Seats: "5"},
		"BP6W7": {Model: "Mazda2", BodyStyle: "Hatchback", EngineCC: "1496", EngineLbl: "1.5L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "5", Seats: "5"},
		"DK6W7": {Model: "Mazda3", BodyStyle: "Sedan", EngineCC: "1998", EngineLbl: "2.0L Skyactiv-G", Fuel: "Gasoline", Trans: "Automatic", Drive: "FWD", Doors: "4", Seats: "5"},
	},
}

var modelYear2010Plus = map[rune]string{
	'A': "2010", 'B': "2011", 'C': "2012", 'D': "2013", 'E': "2014",
	'F': "2015", 'G': "2016", 'H': "2017", 'J': "2018", 'K': "2019",
	'L': "2020", 'M': "2021", 'N': "2022", 'P': "2023", 'R': "2024",
	'S': "2025", 'T': "2026",
}

// resolveWMI ค้นหา WMI จากตารางหรือ prefix rule
func resolveWMI(wmi string) (wmiInfo, bool) {
	if info, ok := wmiRegistry[wmi]; ok {
		return info, true
	}
	if len(wmi) < 2 {
		return wmiInfo{}, false
	}
	switch {
	case strings.HasPrefix(wmi, "JM"):
		return wmiRegistry["JM1"], true
	case strings.HasPrefix(wmi, "JT"):
		return wmiRegistry["JTD"], true
	case strings.HasPrefix(wmi, "JN"):
		return wmiRegistry["JN1"], true
	case strings.HasPrefix(wmi, "JH"):
		return wmiRegistry["JHM"], true
	case strings.HasPrefix(wmi, "MR"), strings.HasPrefix(wmi, "ML"):
		return wmiRegistry["MRH"], true
	case strings.HasPrefix(wmi, "KM"):
		return wmiRegistry["KMH"], true
	case strings.HasPrefix(wmi, "KN"):
		return wmiRegistry["KNA"], true
	case strings.HasPrefix(wmi, "WB"):
		return wmiRegistry["WBA"], true
	case strings.HasPrefix(wmi, "TM"):
		return wmiRegistry["TMB"], true
	case strings.HasPrefix(wmi, "MM"):
		return wmiRegistry["MM8"], true
	case wmi[0] == 'J':
		return wmiInfo{Make: "Unknown", Manufacturer: "Japan OEM", Country: "Japan", Region: "Japan"}, true
	case wmi[0] == 'K':
		return wmiInfo{Make: "Unknown", Manufacturer: "Korea OEM", Country: "South Korea", Region: "Korea"}, true
	case wmi[0] == 'L':
		return wmiInfo{Make: "Unknown", Manufacturer: "China OEM", Country: "China", Region: "China"}, true
	case wmi[0] == 'M':
		return wmiInfo{Make: "Unknown", Manufacturer: "SEA OEM", Country: "Thailand", Region: "SEA"}, true
	case wmi[0] >= '1' && wmi[0] <= '5':
		return wmiInfo{Make: "Unknown", Manufacturer: "North America OEM", Country: "United States", Region: "Americas"}, true
	case wmi[0] == 'W':
		return wmiInfo{Make: "Unknown", Manufacturer: "Germany OEM", Country: "Germany", Region: "Europe"}, true
	}
	return wmiInfo{}, false
}

// decodeVDSByMake ลอง exact VDS ก่อน แล้วค่อย platform line (2 ตัวแรก)
func decodeVDSByMake(make, vds string) (vdsHint, bool) {
	vdsKey := vds
	if len(vdsKey) > 5 {
		vdsKey = vdsKey[:5]
	}
	if table, ok := exactVDSByMake[make]; ok {
		if hint, ok := table[vdsKey]; ok {
			return hint, true
		}
	}
	line := vdsKey
	if len(line) > 2 {
		line = line[:2]
	}
	if table, ok := platformLineCodes[make]; ok {
		if hint, ok := table[line]; ok {
			return hint, true
		}
	}
	return vdsHint{}, false
}
