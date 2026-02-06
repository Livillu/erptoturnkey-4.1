package common

import (
	"database/sql"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

const (
	Psconnection = "server=192.168.1.252;user id=sa;password=dsc@53290529;database=WP01;port=1433"
	Nletter    = "0123456789"//數字判斷
	Aletter    = "QWERTYUIOPLKJHGFDSAZXCVBNM"
	MigVer     = "4.1"
	SellerId   = "53290529"
	SellerName = "璿智國際寵物科技有限公司"
	SellerAddr = "嘉義市東區後湖里保義路327號"
	V3j0002    = "QWERTYUIOPLKJHGFDSAZXCVBNM1234567890.-+"
)
var Errormsg string
var Msg []byte

//公司資料預設值
var MyBan = RoleDescriptionType{SellerId, SellerName, SellerAddr}

//千位數註記，
func StrDelimit(str string, sepstr string, sepcount int) string {
	tmp := strings.LastIndex(str, ".")
	pos := 0
	if tmp > 0 {
		pos = tmp - sepcount
	} else {
		pos = len(str) - sepcount
	}
	for pos > 0 {
		str = str[:pos] + sepstr + str[pos:]
		pos = pos - sepcount
	}
	return str
}

//金額轉中文大寫
func ChMunber(codes string) string {
	var m = make(map[string]string)
	m["0"] = "零"
	m["1"] = "壹"
	m["2"] = "貳"
	m["3"] = "參"
	m["4"] = "肆"
	m["5"] = "伍"
	m["6"] = "陸"
	m["7"] = "柒"
	m["8"] = "捌"
	m["9"] = "玖"
	result := ""
	index := 0
	counts := len(codes)
	for i := 0; i < counts; i++ {
		v := codes[i : i+1]
		index = counts - i
		if !strings.Contains(Nletter, v) {
			break
		} else {
			result += m[v]
			switch index {
			case 12:
				result += "仟"
			case 11:
				result += "佰"
			case 10:
				result += "拾"
			case 9:
				result += "億"
			case 8:
				result += "仟"
			case 7:
				result += "佰"
			case 6:
				result += "拾"
			case 5:
				result += "萬"
			case 4:
				result += "仟"
			case 3:
				result += "佰"
			case 2:
				result += "拾"
			case 1:
				result += "元整"
			}
		}
	}
	return result
}

//發票期別驗證
func InvoiceMonth(invoiceMonth string) string {
	errmsg := "發票[" + invoiceMonth + "]期別格式錯誤!!!!\t"
	sno := []string{"02", "04", "06", "08", "10", "12"}
	if len(invoiceMonth) == 5 {
		yo := invoiceMonth[:3]
		no := invoiceMonth[3:5]
		_, err := strconv.Atoi(yo)
		if err == nil {
			for _, tmp := range sno {
				if tmp == no {
					errmsg = ""
					break
				}
			}
		}
	}
	return errmsg
}

//發票字軌驗證
func InvoiceTrack(invoiceTrack string) string {
	errmsg := "發票[" + invoiceTrack + "]字軌格式錯誤!!!!t"
	no1 := invoiceTrack[:1]
	no2 := invoiceTrack[1:2]
	if len(invoiceTrack) == 2 && strings.Contains(Aletter, no1) && strings.Contains(Aletter, no2) {
		errmsg = ""
	}
	return errmsg
}

//發票號碼驗證
func InvoiceNo(invoiceNo string) string {
	errmsg := "發票[" + invoiceNo + "]號碼格式錯誤!!!!t"
	if len(invoiceNo) == 8 {
		_, err := strconv.Atoi(invoiceNo)
		if err == nil {
			errmsg = ""
		}
	}
	return errmsg
}

//發票申請組數驗證
func InvoiceBooks(invoiceBooks int) string {
	errmsg := "發票[" + strconv.Itoa(invoiceBooks) + "]組數格式錯誤!!!!t"
	if invoiceBooks > 0 {
		errmsg = ""
	}
	return errmsg
}

//當前日期時間
func GetCurrentTime() (DateType, TimeType) {
	t := time.Now()
	return DateType(t.Format("20060102")), TimeType(t.Format("15:04:05"))
}

//銷貨資料查詢參數
type InvoiceSearch struct {
	Tdate  string //日期20170812
	Tstuts string //狀態 Y(OK),V(CNACEL)
	Tb2w   string //1(b2c),2(b2b)
}

//銷貨資料查詢
func InvoiceLists(c InvoiceSearch) string {
	tmps := ""
	sqlstring := "SELECT TG014 FROM COPTG WHERE TG021 like $1 AND TG023=$2 AND TG017=$3 AND TG014<>''"
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, c.Tdate+"%", c.Tstuts, c.Tb2w)
	for rows.Next() {
		var InvoiceNumber string
		rows.Scan(&InvoiceNumber)
		if tmps != "" {
			tmps += ","
		}
		tmps += InvoiceNumber
	}
	return tmps
}

type FMain struct {
	InvoiceNumber string `xml:"InvoiceNumber"`
	InvoiceDate   string `xml:"InvoiceDate"`
	Identifier    string `xml:"Identifier"`
	Name          string `xml:"Name"`
	SalesAmount   string `xml:"SalesAmount"`
	TaxRate       string `xml:"TaxRate"`
	TaxAmount     string `xml:"TaxAmount"`
	TotalAmount   string `xml:"TotalAmount"`
	InvoiceState  string `xml:"InvoiceState"`
}

//Clinet銷貨資料查詢參數
type InvoSearch struct {
	InvoiceNumber string `xml:"InvoiceNumber"`
	InvoiceDate1  string `xml:"InvoiceDate1"`
	InvoiceDate2  string `xml:"InvoiceDate2"`
	Identifier    string `xml:"Identifier"`
}

//Clinet銷貨資料
func InvoDisplay(c InvoSearch) *[]FMain {
	var tmps []FMain
	sqlstring := "SELECT TG014,TG021,TG015,TG007,CAST(TG045 as NUMERIC( 10, 2)) TG045,"
	sqlstring += "CAST(TG044 as NUMERIC( 10, 2)) TG044,"
	sqlstring += "CAST(TG046 as NUMERIC( 10, 2)) TG046,"
	sqlstring += "CAST((TG045+TG046 ) as NUMERIC( 10, 2)) tolamount,"
	sqlstring += "'1' UDF_state FROM COPTG WHERE TG023='Y' AND TG014<>''"
	if c.Identifier != "" {
		sqlstring += " AND TG015='" + c.Identifier + "'"
	}
	if c.InvoiceDate1 != "" {
		if c.InvoiceDate2 == "" {
			sqlstring += " AND TG021='" + c.InvoiceDate1 + "'"
		} else {
			sqlstring += " AND (TG021 BETWEEN '" + c.InvoiceDate1 + "' AND '" + c.InvoiceDate2 + "')"
		}
	}
	if c.InvoiceNumber != "" {
		sqlstring += " AND TG014='" + c.InvoiceNumber + "'"
	}
	sqlstring += " ORDER BY TG021,TG014"
	fmt.Println(sqlstring)
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	db.Query(sqlstring)
	rows, err := db.Query(sqlstring)
	fmt.Println("rows:",rows)
	fmt.Println("err:",err)
	for rows.Next() {
		var InvoiceNumber, InvoiceDate, Identifier, Name, SalesAmount, TaxRate, TaxAmount, TotalAmount, InvoiceState sql.NullString
		rows.Scan(&InvoiceNumber, &InvoiceDate, &Identifier, &Name, &SalesAmount, &TaxRate, &TaxAmount, &TotalAmount, &InvoiceState)
		fmt.Println(InvoiceNumber.String, InvoiceDate.String, Identifier.String, Name.String, SalesAmount.String, TaxRate.String, TaxAmount.String, TotalAmount.String, InvoiceState.String);
		tmp := FMain{InvoiceNumber.String, InvoiceDate.String, Identifier.String, Name.String, SalesAmount.String, TaxRate.String, TaxAmount.String, TotalAmount.String, InvoiceState.String}
		tmps = append(tmps, tmp)
	}
	return &tmps
}

//銷貨退回(折讓)
func AllowanceLists(invoiceSearch InvoiceSearch) string {
	tmps := ""
	sqlstring := "SELECT TI001+'-'+TI002 as TI001 FROM [dbo].[COPTI] INNER JOIN [dbo].[COPTJ] ON COPTJ.TJ001=COPTI.TI001 AND COPTJ.TJ002=COPTI.TI002 WHERE TI003=$1 AND TI019=$2 AND TI014<>'' AND TI013=$3 AND (TJ030='2' OR (TJ030='1' AND LEN(TI068)=10))"
	//銷貨退回取消
	if invoiceSearch.Tstuts == "V" {
		sqlstring = "SELECT TI001+'-'+TI002 as TI001 FROM [dbo].[COPTI] INNER JOIN [dbo].[COPTJ] ON COPTJ.TJ001=COPTI.TI001 AND COPTJ.TJ002=COPTI.TI002 WHERE [COPTI].MODI_DATE=$1 AND TI019=$2 AND TI014<>'' AND TI013=$3 AND (TJ030='2' OR (TJ030='1' AND LEN(TI068)=10))"
	}
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, invoiceSearch.Tdate, invoiceSearch.Tstuts, invoiceSearch.Tb2w)
	for rows.Next() {
		var allowanceNumber string
		rows.Scan(&allowanceNumber)
		if tmps != "" {
			tmps += ","
		}
		tmps += allowanceNumber
	}
	return tmps
}

//採購退回(折讓)
func BuyAllowanceLists(c InvoiceSearch) string {
	tmps := ""
	sqlstring := "SELECT TI001+'-'+TI002 TI001 FROM PURTI WHERE TI014=$1 AND TI013=$2 AND TI018<>'' AND TI009=$3"
	if c.Tstuts == "V" {
		sqlstring = "SELECT TI001+'-'+TI002 TI001 FROM PURTI WHERE MODI_DATE=$1 AND TI013=$2 AND TI018<>'' AND TI009=$3"
	}
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, c.Tdate, c.Tstuts, c.Tb2w)
	for rows.Next() {
		var allowanceNumber string
		rows.Scan(&allowanceNumber)
		if tmps != "" {
			tmps += ","
		}
		tmps += allowanceNumber
	}
	return tmps
}

func StrTnumber(c string) string {
	n := string(c)
	s, err := strconv.Atoi(n)
	if err == nil {
		n = strconv.Itoa(s)
	}
	return n
}

//Utf8長度
func Clen(val string) int {
	return len([]rune(val))
}

func SequenceChecked(c string) string {
	n := string(c)
	errmsg := "明細排列序號欄位錯誤!!!\t"
	s, err := strconv.Atoi(n)
	if err == nil && s < 10000 {
		errmsg = ""
	}
	return errmsg
}

type RoleDescriptionType struct {
	Identifier BAN    `xml:"Identifier"`
	Name       string `xml:"Name"`
	Address    string `xml:"Address,omitempty"`
}

func (c RoleDescriptionType) Checked() string {
	errmsg := ""
	if c.Identifier == "" {
		errmsg += "識別碼欄位錯誤!!!\t"
	}
	if c.Name == "" || Clen(c.Name) > 60 {
		errmsg += "名稱欄位錯誤!!!\t"
	}
	if c.Address != "" && Clen(c.Address) > 100 {
		errmsg += "地址欄位錯誤!!!\t"
	}
	return errmsg
}

//自己公司RoleDescription
func (c RoleDescriptionType) Myselfe(banid string) *RoleDescriptionType {
	sqlstring := "SELECT TOP 1 ML007,ML003,ML012 FROM CMSML WHERE ML007=$1"
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, banid)
	var Identifier BAN
	var Name, Address sql.NullString
	err := row.Scan(&Identifier, &Name, &Address)
	if err != nil {
		fmt.Println(err)
	} else {
		c = RoleDescriptionType{Identifier, Name.String, Address.String}
	}
	return &c
}

//供應商RoleDescription
func (c RoleDescriptionType) Seller(banid string) *RoleDescriptionType {
	sqlstring := "SELECT MA005,MA003,'' FROM PURMA WHERE MA005=$1"
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, banid)
	var Identifier BAN
	var Name, Address sql.NullString
	err := row.Scan(&Identifier, &Name, &Address)
	if err != nil {
		fmt.Println(err)
	} else {
		c = RoleDescriptionType{Identifier, Name.String, Address.String}
	}
	return &c
}

//客戶RoleDescription
func (c RoleDescriptionType) Buyer(banid string) *RoleDescriptionType {
	sqlstring := "SELECT (CASE WHEN MA010='' THEN '0000000000' ELSE MA010 END) MA010,MA003,'' FROM dbo.COPMA WHERE MA001=$1"
	db, _ := sql.Open("mssql", Psconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, banid)
	var Identifier BAN
	var Name, Address sql.NullString
	err := row.Scan(&Identifier, &Name, &Address)
	if err != nil {
		fmt.Println(err)
	} else {
		c = RoleDescriptionType{Identifier, Name.String, Address.String}
	}
	return &c
}

type MessageTypeEnum string

func (c MessageTypeEnum) String() string {
	return string(c)
}
func (c MessageTypeEnum) Checked() string {
	n := string(c)
	errmsg := "MIG 表單[" + n + "]格式錯誤!!!!\t"
	msgtype := []string{"A0101", "A0102", "A0201", "A0202", "A0301", "A0302", "B0101", "B0102", "B0201", "B0202", "E0401", "E0402", "E0501","E0502","E0503","E0504","F0401","F0501","F0701","G0401","G0501"}
	for _, val := range msgtype {
		if n == val {
			errmsg = ""
			break
		}
	}
	return errmsg
}

type InvoiceTypeEnum string

func (c InvoiceTypeEnum) String() string {
	return string(c)
}

/*
07： 一般稅額計算之電子發
票
08：特種稅額計算之電子發
票
*/
func (c InvoiceTypeEnum) Checked() string {
	n := string(c)
	errmsg := "發票類別[" + n + "]格式錯誤!!!!\t"
	if strings.Contains("07,08", n) {
		errmsg = ""
	}
	return errmsg
}

type AllowanceNumberType string

func (c AllowanceNumberType) String() string {
	return string(c)
}

/*
折讓單號規定跨年亦不得重複，否則系統將予以剔退
*/
func (c AllowanceNumberType) Checked() string {
	n := string(c)
	errmsg := "折讓單[" + n + "]格式錯誤!!!!\t"
	if len(n) < 17 {
		errmsg = ""
	}
	return errmsg
}

type AllowanceTypeEnum string

func (c AllowanceTypeEnum) String() string {
	return string(c)
}
func (c AllowanceTypeEnum) Checked() string {
	n := string(c)
	errmsg := "折讓證明單類別[" + n + "]格式錯誤!!!!\t"
	if len(n) == 1 && strings.Contains("12", n) {
		errmsg = ""
	}
	return errmsg
}

type BAN string

func (c BAN) String() string {
	return string(c)
}

/*
B2B 交易填入買方/賣方-營業人統一編號
B2C 交易賣方填入統一編號/買方則填入 10 個 "0"*/
func (c BAN) Checked() string {
	n := string(c)
	errmsg := "統一編號[" + n + "]格式錯誤!!!!\t"
	_, err := strconv.Atoi(n)
	if err == nil && (len(n) == 8 || len(n) == 10) {
		errmsg = ""
	}
	return errmsg
}

type BuyerRemarkEnum string

func (c BuyerRemarkEnum) String() string {
	return string(c)
}

/*
1：得抵扣之進貨及費用
2：得抵扣之固定資產
3：不得抵扣之進貨及費用
4：不得抵扣之固定資產*/
func (c BuyerRemarkEnum) Checked() string {
	n := string(c)
	errmsg := "買受人註記[" + n + "]格式錯誤!!!!\t"
	if n == "" {
		errmsg = ""
	} else if len(n) == 1 && strings.Contains("1234", n) {
		errmsg = ""
	}
	return errmsg
}

type CustomsClearanceMarkEnum string

func (c CustomsClearanceMarkEnum) String() string {
	return string(c)
}

/*
1：非經海關出口
2：經海關出口
(若為零稅率發票，此
為必填欄位)
*/
func (c CustomsClearanceMarkEnum) Checked() string {
	n := string(c)
	errmsg := "通關方式[" + n + "]格式錯誤!!!!\t"
	if n == "" {
		errmsg = ""
	} else if len(n) == 1 && strings.Contains("12", n) {
		errmsg = ""
	}
	return errmsg
}

type InvoiceNumberType string

/*
含字軌
範例：
QQ12345678
*/
func (c InvoiceNumberType) String() string {
	return string(c)
}
func (c InvoiceNumberType) Checked() string {
	n := string(c)
	errmsg := "發票編號[" + n + "]格式錯誤!!!!\t"
	if len(n) == 10 && strings.Contains(Aletter, n[:1]) && strings.Contains(Aletter, n[1:2]) {
		_, err := strconv.Atoi(n[2:8])
		if err == nil {
			errmsg = ""
		}
	}
	return errmsg
}

type DonateMarkEnum string

func (c DonateMarkEnum) String() string {
	return string(c)
}

/*
0：非捐贈發票
1：捐贈發票境外電商營業人可選擇提供買受人於交易前或交易時以捐贈碼索取雲端發票，參閱註。
*/
func (c DonateMarkEnum) Checked() string {
	n := string(c)
	errmsg := "捐贈註記[" + n + "]格式錯誤!!!!\t"
	if len(n) == 1 && strings.Contains("01", n) {
		errmsg = ""
	}
	return errmsg
}

type TaxTypeEnum string

func (c TaxTypeEnum) String() string {
	return string(c)
}

/*
1：應稅
2：零稅率
3：免稅
4：應稅(特種稅率)
9：混合應稅與免稅或零稅率(限訊
息 C0401 使用)
*/
func (c TaxTypeEnum) Checked() string {
	n := string(c)
	errmsg := "稅率註記[" + n + "]格式錯誤!!!!\t"
	if len(n) == 1 && strings.Contains("12349", n) {
		errmsg = ""
	}
	return errmsg
}

type CarrierTypeEnum string

/*
載具類別號碼為6碼， 共通性載
具類別號碼如下：
1. 手機條碼為3J0002
2. 自然人憑證條碼為CQ0001
境外電商營業人：• 依照統一發票使用辦法第 7-1 條第 2 款規定「本法第 6 條第 4 款所定營業人應開立雲端發票交付買受人」
• 應提供買受人以財政部核准之跨境電商電子郵件載具(即消費者之電子郵件信箱)索取雲端發票，填入載具類別號碼為： 5G0001
• 可選擇提供買受人以共通性載具索取雲端發票

手機條碼
    由Code39組成，總長度為8碼字元
    第一碼必為『/』
    其餘七碼則由數字【0-9】、大寫英文【A-Z】與特殊符號【.】【-】【+】組成
    手機條碼申請
自然人憑證條碼CQ0001
    總長度為16碼字元
    前兩碼為大寫英文【A-Z】
    後14碼為數字【0-9】
    自然人憑證申請
*/
func (c CarrierTypeEnum) String() string {
	return string(c)
}

func (c CarrierTypeEnum) Checked(CarrierId1, CarrierId2, PrintMark, BuyerId string) string {
	n := string(c)
	result := "載具類別號碼[" + n + "]格式錯誤!!!!\t"
	if n == "" && CarrierId1 == "" && CarrierId2 == "" {
		result = ""
	} else {
		msgtype := []string{"3J0002", "CQ0001", "5G0001"}
		for _, val := range msgtype {
			if n == val {
				result = carriervalue(n, CarrierId1, CarrierId2, PrintMark, BuyerId)
				break
			}
		}
	}
	return result
}
func carriervalue(CarrierType, CarrierId1, CarrierId2, PrintMark, BuyerId string) string {
	errmsg := ""
	switch CarrierType {
	case "3J0002":
		errmsg = c3J0002(CarrierId1)
		if errmsg == "" {
			errmsg = c3J0002(CarrierId2)
		}
		break
	case "CQ0001":
		errmsg = cCQ0001(CarrierId1)
		if errmsg == "" {
			errmsg = cCQ0001(CarrierId2)
		}
		break
	case "5G0001":
		errmsg = c5G0001(CarrierId1)
		if errmsg == "" {
			errmsg = c5G0001(CarrierId2)
		}
		break
	}
	if BuyerId == "0000000000" {
		if PrintMark != "N" {
			errmsg += "PrintMark需等於[N]\t"
		}
	} else if PrintMark != "Y" {
		errmsg += "PrintMark需等於[Y]\t"
	}
	return errmsg
}

func c3J0002(CarrierId string) string {
	errmsg := ""
	if len(CarrierId) != 8 {
		errmsg = "CarrierId:長度錯誤!!!\t"
	} else if CarrierId[:1] != "/" {
		errmsg = "CarrierId:編碼錯誤!!!\t"
	} else {
		for v := 1; v < 8; v++ {
			if !strings.Contains(V3j0002, CarrierId[v:v+1]) {
				errmsg = "CarrierId:編碼錯誤!!!\t"
				break
			}
		}
	}
	return errmsg
}
func cCQ0001(CarrierId string) string {
	errmsg := ""
	if len(CarrierId) != 16 {
		errmsg = "CarrierId:長度錯誤!!!\t"
	} else {
		for i := 0; i < 16; i++ {
			v := CarrierId[i : i+1]
			if i < 2 {
				if !strings.Contains(Aletter, v) {
					errmsg = "CarrierId:編碼錯誤!!!\t"
					break
				}
			} else if !strings.Contains(Nletter, v) {
				errmsg = "CarrierId:編碼錯誤!!!\t"
				break
			}
		}
	}
	return errmsg
}
func c5G0001(NpoBan string) string {
	errmsg := ""
	counts := len(NpoBan)
	if counts < 3 || counts > 7 {
		errmsg = "愛心編碼錯誤長度錯誤!!!\t"
	} else {
		for i := 0; i < counts; i++ {
			v := NpoBan[i : i+1]
			if !strings.Contains(Nletter, v) {
				errmsg = "愛心編碼錯誤!!!\t"
				break
			}
		}
	}
	return errmsg
}

/*捐贈碼5G0001
  總長度為3至7碼字元
  全部由數字【0-9】組成
  捐贈碼查詢
*/
func NpoBanCheck(NpoBan, DonateMark, PrintMark string) string {
	errmsg := ""
	if DonateMark == "1" {
		errmsg = c5G0001(NpoBan)
		if PrintMark != "N" {
			errmsg += "PrintMark需等於[N]\t"
		}
	}
	return errmsg
}

type DateType string

func (c DateType) String() string {
	return string(c)
}

/*
/台灣時區僅支援西元年方式
例:20170101*/
func (c DateType) Checked() string {
	n := string(c)
	errmsg := "日期[" + n + "]格式錯誤!!!!\t"
	const shortForm = "20060102"
	_, err := time.Parse(shortForm, n)
	if err == nil {
		errmsg = ""
	}
	return errmsg
}

type TimeType string

func (c TimeType) String() string {
	return string(c)
}
func (c TimeType) Checked() string {
	n := string(c)
	errmsg := "時間格式[" + n + "]格式錯誤!!!!\t"
	_, err := time.Parse("15:04:05", n)
	if err == nil {
		errmsg = ""
	}
	return errmsg
}

type BondedAreaEnum string

func (c BondedAreaEnum) String() string {
	return string(c)
}

/*
1： 符合加值型及非加值型營業稅法第 7 條第 4 款規定(買受人為保稅區營業人)
2： 符合加值型及非加值型營業稅法第 7 條第 7 款規定(買受人為遠洋漁業營業人)
3:符合自由貿易港區設置管理條例第28條第1項第1款及第 4 款規定(買受人為自由貿易港區營業人)
4.其他
*/
func (c BondedAreaEnum) Checked() string {
	n := string(c)
	errmsg := "買受人簽署適用零稅率註記[" + n + "]格式錯誤!!!!\t"
	if n == "" {
		errmsg = ""
	} else if len(n) == 1 && strings.Contains("1234", n) {
		errmsg = ""
	}
	return errmsg
}

/*value="[0,0.01,0.02,0.05,0.15,0.2 5]"*/
type TaxRateEnum float64


func (c TaxRateEnum) Checked() string {
	n := float64(c)
	errmsg := "稅率欄位[" + fmt.Sprintf("%v", n) + "]格式錯誤!!!!\t"
	if c >-1 && c <= 0.25 {
		errmsg = ""
	}
	return errmsg
}

type ZeroTaxRateReasonEnum string
func (c ZeroTaxRateReasonEnum) String() string{
	return string(c)
}
func (c ZeroTaxRateReasonEnum) Checked() string{
	n := string(c)
	errmsg := "零稅率原因[" + n + "]格式錯誤!!!!\t"
	if n == "" {
		errmsg = ""
	} else if len(n) == 2 && strings.Contains("71,72,73,74,75,76,77,78,79", n) {
		errmsg = ""
	}
	return errmsg
}
type CurrencyCodeEnum string

func (c CurrencyCodeEnum) String() string {
	return string(c)
}
func (c CurrencyCodeEnum) Checked() string {
	n := string(c)
	errmsg := "幣別類型[" + n + "]格式錯誤!!!!\t"
	if n == "" {
		errmsg = ""
	} else if len(n) == 3 {
		n = strings.ToUpper(n)
		currency := map[string]string{
			"AED": "United Arab Emirates,Dirhams",
			"AFN": "Afghanistan, Afghanis",
			"ALL": "Albania, Leke",
			"AMD": "Armenia, Drams",
			"ANG": "Netherlands Antilles,Guilders (also called Florins)",
			"AOA": "Angola, Kwanza",
			"ARS": "Argentina, Pesos",
			"AUD": "Australia, Dollars",
			"AWG": "Aruba, Guilders (alsocalled Florins)",
			"AZN": "Azerbaijan, New Manats",
			"BAM": "Bosnia and Herzegovina,Convertible Marka",
			"BBD": "Barbados, Dollars",
			"BDT": "Bangladesh, Taka",
			"BGN": "Bulgaria, Leva",
			"BHD": "Bahrain, Dinars",
			"BIF": "Burundi, Francs",
			"BMD": "Bermuda, Dollars",
			"BND": "Brunei Darussalam,Dollars",
			"BOB": "Bolivia, Bolivianos",
			"BRL": "Brazil, Brazil Real",
			"BSD": "Bahamas, Dollars",
			"BTN": "Bhutan, Ngultrum",
			"BWP": "Botswana, Pulas",
			"BYR": "Belarus, Rubles",
			"BZD": "Belize, Dollars",
			"CAD": "Canada, Dollars",
			"CDF": "Congo/Kinshasa,Congolese Francs",
			"CHF": "Switzerland, Francs",
			"CLP": "Chile, Pesos",
			"CNY": "China, Yuan Renminbi",
			"COP": "Colombia, Pesos",
			"CRC": "Costa Rica, Colones",
			"CUP": "Cuba, Pesos",
			"CVE": "Cape Verde, Escudos",
			"CYP": "Cyprus, Pounds (expires 2008-Jan-31)",
			"CZK": "Czech Republic, Koruny",
			"DJF": "Djibouti, Francs",
			"DKK": "Denmark, Kroner",
			"DOP": "Dominican Republic, Pesos",
			"DZD": "Algeria, Algeria Dinars",
			"EGP": "Egypt, Pounds",
			"ERN": "Eritrea, Nakfa",
			"ETB": "Ethiopia, Birr",
			"EUR": "Euro Member Countries,Euro",
			"FJD": "Fiji, Dollars",
			"FKP": "Falkland Islands (Malvinas), Pounds",
			"GBP": "United Kingdom, Pounds",
			"GEL": "Georgia, Lari",
			"GGP": "Guernsey, Pounds",
			"GHS": "Ghana, Cedis",
			"GIP": "Gibraltar, Pounds",
			"GMD": "Gambia, Dalasi",
			"GNF": "Guinea, Francs",
			"GTQ": "Guatemala, Quetzales",
			"GYD": "Guyana, Dollars",
			"HKD": "Hong Kong, Dollars",
			"HNL": "Honduras, Lempiras",
			"HRK": "Croatia, Kuna",
			"HTG": "Haiti, Gourdes",
			"HUF": "Hungary, Forint",
			"IDR": "Indonesia, Rupiahs",
			"ILS": "Israel, New Shekels",
			"IMP": "Isle of Man, Pounds",
			"INR": "India, Rupees",
			"IQD": "Iraq, Dinars",
			"IRR": "Iran, Rials",
			"ISK": "Iceland, Kronur",
			"JEP": "Jersey, Pounds",
			"JMD": "Jamaica, Dollars",
			"JOD": "Jordan, Dinars",
			"JPY": "Japan, Yen",
			"KES": "Kenya, Shillings",
			"KGS": "Kyrgyzstan, Soms",
			"KHR": "Cambodia, Riels",
			"KMF": "Comoros, Francs",
			"KPW": "Korea (North), Won",
			"KRW": "Korea (South), Won",
			"KWD": "Kuwait, Dinars",
			"KYD": "Cayman Islands, Dollars",
			"KZT": "Kazakhstan, Tenge",
			"LAK": "Laos, Kips",
			"LBP": "Lebanon, Pounds",
			"LKR": "Sri Lanka, Rupees",
			"LRD": "Liberia, Dollars",
			"LSL": "Lesotho, Maloti",
			"LTL": "Lithuania, Litai",
			"LVL": "Latvia, Lati",
			"LYD": "Libya, Dinars",
			"MAD": "Morocco, Dirhams",
			"MDL": "Moldova, Lei",
			"MGA": "Madagascar, Ariary",
			"MKD": "Macedonia, Denars",
			"MMK": "Myanmar (Burma), Kyats",
			"MNT": "Mongolia, Tugriks",
			"MOP": "Macau, Patacas",
			"MRO": "Mauritania, Ouguiyas",
			"MTL": "Malta, Liri (expires 2008-Jan-31)",
			"MUR": "Mauritius, Rupees",
			"MVR": "Maldives (Maldive Islands), Rufiyaa",
			"MWK": "Malawi, Kwachas",
			"MXN": "Mexico, Pesos",
			"MYR": "Malaysia, Ringgits",
			"MZN": "Mozambique, Meticais",
			"NAD": "Namibia, Dollars",
			"NGN": "Nigeria, Nairas",
			"NIO": "Nicaragua, Cordobas",
			"NOK": "Norway, Krone",
			"NPR": "Nepal, Nepal Rupees",
			"NZD": "New Zealand, Dollars",
			"OMR": "Oman, Rials",
			"PAB": "Panama, Balboa",
			"PEN": "Peru, Nuevos Soles",
			"PGK": "Papua New Guinea, Kina",
			"PHP": "Philippines, Pesos",
			"PKR": "Pakistan, Rupees",
			"PLN": "Poland, Zlotych",
			"PYG": "Paraguay, Guarani",
			"QAR": "Qatar, Rials",
			"RON": "Romania, New Lei",
			"RSD": "Serbia, Dinars",
			"RUB": "Russia, Rubles",
			"RWF": "Rwanda, Rwanda Francs",
			"SAR": "Saudi Arabia, Riyals",
			"SBD": "Solomon Islands, Dollars",
			"SCR": "Seychelles, Rupees",
			"SDG": "Sudan, Pounds",
			"SEK": "Sweden, Kronor",
			"SGD": "Singapore, Dollars",
			"SHP": "Saint Helena, Pounds",
			"SLL": "Sierra Leone, Leones",
			"SOS": "Somalia, Shillings",
			"SPL": "Seborga, Luigini",
			"SRD": "Suriname, Dollars",
			"STD": "Sao Tome and Principe,Dobras",
			"SVC": "El Salvador, Colones",
			"SYP": "Syria, Pounds",
			"SZL": "Swaziland, Emalangeni",
			"THB": "Thailand, Baht",
			"TJS": "Tajikistan, Somoni",
			"TMM": "Turkmenistan, Manats",
			"TND": "Tunisia, Dinars",
			"TOP": "Tonga, Pa'anga",
			"TRY": "Turkey, New Lira",
			"TTD": "Trinidad and Tobago,Dollars",
			"TVD": "Tuvalu, Tuvalu Dollars",
			"TWD": "Taiwan, New Dollars",
			"TZS": "Tanzania, Shillings",
			"UAH": "Ukraine, Hryvnia",
			"UGX": "Uganda, Shillings",
			"USD": "United States of America,Dollars",
			"UYU": "Uruguay, Pesos",
			"UZS": "Uzbekistan, Sums",
			"VEB": "Venezuela, Bolivares(expires 2008-Jun-30)",
			"VEF": "Venezuela, Bolivares Fuertes",
			"VND": "Viet Nam, Dong",
			"VUV": "Vanuatu, Vatu",
			"WST": "Samoa, Tala",
			"XAF": "Communaute Financiere Africaine BEAC, Francs",
			"XAG": "Silver, Ounces",
			"XAU": "Gold, Ounces",
			"XCD": "East Caribbean Dollars",
			"XDR": "International Monetary Fund (IMF) Special Drawing Rights",
			"XOF": "Communaute Financiere Africaine BCEAO, Francs",
			"XPD": "Palladium Ounces",
			"XPF": "Comptoirs Francais du Pacifique Francs",
			"XPT": "Platinum, Ounces",
			"YER": "Yemen, Rials",
			"ZAR": "South Africa, Rand",
			"ZMK": "Zambia, Kwacha",
			"ZWD": "Zimbabwe, Zimbabwe Dollars",
		}
		for key := range currency {
			if n == key {
				errmsg = ""
				break
			}
		}
	}
	return errmsg
}

//使用者完成指派工作自動寄信
const (
	user     = "assess-system@dasesing.com"
	password = "168As@!"
	host     = "192.168.1.5:25"
)

type unencryptedAuth struct {
	smtp.Auth
}

func (a unencryptedAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	s := *server
	s.TLS = true
	return a.Auth.Start(&s)
}

type SendMailContex struct {
	Mailtype string //html OR ''
	To       string
	Subject  string
	Body     string
}

func (c SendMailContex) SendMail() error {
	hp := strings.Split(host, ":")
	auth := unencryptedAuth{
		smtp.PlainAuth(
			"",
			user,
			password,
			hp[0],
		),
	}
	content_type := "Content-Type: text/plain; charset=UTF-8"
	if c.Mailtype != "" {
		content_type = "Content-Type: text/" + c.Mailtype + "; charset=UTF-8"
	}

	msg := []byte("To: " + c.To + "\r\nFrom: " + user + ">\r\nSubject: " + c.Subject + "\r\n" + content_type + "\r\n\r\n" + c.Body)
	send_to := strings.Split(c.To, ";")
	err := newSendMail(host, auth, user, send_to, msg)
	if err != nil {
		fmt.Println("Send ", c.To, " mail error:", err)
	} else {
		fmt.Println("Send ", c.To, " mail success!")
	}
	return err
}

func newSendMail(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
	c, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer c.Close()
	if err = c.Hello("localhost"); err != nil {
		return err
	}
	err = c.Auth(a)
	if err != nil {
		return err
	}
	if err = c.Mail(from); err != nil {
		fmt.Printf("mail\n")
		return err
	}
	for _, addr := range to {
		if err = c.Rcpt(addr); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	_, err = w.Write(msg)
	if err != nil {
		return err
	}
	err = w.Close()
	if err != nil {
		return err
	}
	return c.Quit()
}

type MonthInvoice struct {
	IstarNo    int64
	IsendNo    int64
	IcurrentNo int64
}

func CurrentInvoce(invoice, date string) string {
	errmsg := "發票:" + invoice + "非當月使用中電子發票!!!!"
	//isok:=false
	inno, err := strconv.ParseInt(invoice[2:10], 10, 64)
	if err == nil {
		sqlstring := "SELECT SUBSTRING(MB006,3,8) MB006, SUBSTRING(MB007,3,8) MB007,SUBSTRING(MB008,3,8) MB008 FROM [TAXMB] WHERE SUBSTRING(MB006, 1, 2)=$1 AND (MB003=$2 OR MB003=$2) AND SUBSTRING(MB008, 3, 8)>=$3"
		db, _ := sql.Open("mssql", Psconnection)
		defer db.Close()
		rows, _ := db.Query(sqlstring, invoice[:2], date, invoice[2:10])
		for rows.Next() {
			var tmp MonthInvoice
			rows.Scan(&tmp.IstarNo, &tmp.IsendNo, &tmp.IcurrentNo)
			if inno >= tmp.IstarNo && inno <= tmp.IsendNo {
				errmsg = ""
				break
			}
		}
	}

	return errmsg
}

func Uppack(mig string) string {
	//mig = `Z:\MP4500SCAN\`
	switch mig {
	case "A0101":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0101\SRC\`
	case "A0102":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0102\SRC\`
	case "A0201":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0201\SRC\`
	case "A0202":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0202\SRC\`
	case "A0301":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0301\SRC\`
	case "A0302":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\A0303\SRC\`
	case "B0101":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\B0101\SRC\`
	case "B0102":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\B0102\SRC\`
	case "B0201":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\B0201\SRC\`
	case "B0202":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BEXCHANGE\B0202\SRC\`
	case "A0401":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BSTORAGE\A0401\SRC\`
	case "A0501":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BSTORAGE\A0501\SRC\`
	case "B0501":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BSTORAGE\B0501\SRC\`
	case "B0401":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BSTORAGE\B0401\SRC\`
	case "A0601":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2BSTORAGE\A0601\SRC\`
	case "C0401":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2CSTORAGE\C0401\SRC\`
	case "C0501":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2CSTORAGE\C0501\SRC\`
	case "C0701":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2CSTORAGE\C0701\SRC\`
	case "D0401":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2CSTORAGE\D0401\SRC\`
	case "D0501":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2CSTORAGE\D0501\SRC\`
	case "E0401":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2PMESSAGE\E0401\SRC\`
	case "E0402":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2PMESSAGE\E0402\SRC\`
	case "E0501":
		mig = `C:\Program Files\EINVTurnkey\UpCast\B2PMESSAGE\E0501\SRC\`
	}
	return mig
}
