package turnkey

import (
	"database/sql"
	//"erptoturnkey/common"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	//"reflect"
	//"strconv"
)

const Tkconnection = "server=erp;user id=sa;password=1234_DS;database=einvTurnkey;port=1433"

/*SELECT seqno, subseqno, uuid, message_type, category_type, process_type,
     from_party_id, to_party_id, message_dts, character_count, status,
     in_out_bound, from_routing_id, to_routing_id, invoice_identifier
FROM turnkey_message_log;*/
/* A0102 -----------------------------------------------*/
// InvoiceConfirm is generated from an XSD element
type TurnkeyMessage struct {
	Message_type  string `xml:"Message_type"` //A0102
	InvoiceNumber string `xml:"InvoiceNumber"`
	InvoiceDate   string `xml:"InvoiceDate"`
	ReceiveBan    string `xml:"ReceiveBan"`
	SendBan       string `xml:"SendBan"`
	ReceiveDate   string `xml:"ReceiveDate"`
	ReceiveTime   string `xml:"ReceiveTime"`
	Status        string `xml:"Status"`
	InOutBound    string `xml:"InOutBound"`
}

type SrarchMessage struct {
	Message_type  string
	InvoiceNumber string
	InvoiceDate   string
	ReceiveDate   string
	Status        string
	InOutBound    string
}

//	A0101XM5053555120171225
//	開立類，為開立日期
//	回覆類，為原訊息之開立日期
//	取消類，取消日期
//	拒收類，拒收日期
//
//	狀態說明：
//	G：處理完成(發票已上傳完成)
//	C：確認(Server 已確認收到發票)
//	P：處理中
//	E：錯誤
//	I：中斷
//
//	20171227104832390
func (c TurnkeyMessage) Views(parmat SrarchMessage) *[]TurnkeyMessage {
	tmps := []TurnkeyMessage{}
	sqlstring := "SELECT MESSAGE_TYPE,SUBSTRING(INVOICE_IDENTIFIER, 6, 10) InvoiceNumber,SUBSTRING(INVOICE_IDENTIFIER, 16, 8) InvoiceDate,"
	sqlstring += "FROM_PARTY_ID,TO_PARTY_ID, SUBSTRING(MESSAGE_DTS,1,8) ReceiveDate, SUBSTRING(MESSAGE_DTS,9,6) ReceiveTime, STATUS,IN_OUT_BOUND"
	sqlstring += " FROM TURNKEY_MESSAGE_LOG"
	sqlwhere := ""
	if parmat.Message_type != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "MESSAGE_TYPE='" + parmat.Message_type + "'"
	}
	if parmat.InvoiceNumber != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(INVOICE_IDENTIFIER, 6, LEN(INVOICE_IDENTIFIER)-13)='" + parmat.InvoiceNumber + "'"
	}
	if parmat.InvoiceDate != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(INVOICE_IDENTIFIER, LEN(INVOICE_IDENTIFIER)-7,8)='" + parmat.InvoiceDate + "'"
	}
	if parmat.ReceiveDate != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(MESSAGE_DTS, 1, 8)='" + parmat.ReceiveDate + "'"
	}
	if parmat.Status != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "STATUS IN ('" + parmat.Status + "')"
	}
	if parmat.InOutBound != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "IN_OUT_BOUND='" + parmat.InOutBound + "'"
	}
	if sqlwhere != "" {
		sqlstring += " WHERE " + sqlwhere
	}
	sqlstring += " ORDER BY MESSAGE_DTS"
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	for rows.Next() {
		var Message_type, InvoiceNumber, InvoiceDate, ReceiveBan, SendBan, ReceiveDate, ReceiveTime, Status, InOutBound sql.NullString
		err := rows.Scan(&Message_type, &InvoiceNumber, &InvoiceDate, &ReceiveBan, &SendBan, &ReceiveDate, &ReceiveTime, &Status, &InOutBound)
		if err != nil {
			fmt.Println(err)
		} else {
			tmp := TurnkeyMessage{Message_type.String, InvoiceNumber.String, InvoiceDate.String, ReceiveBan.String, SendBan.String, ReceiveDate.String, ReceiveTime.String, Status.String, InOutBound.String}
			tmps = append(tmps, tmp)
		}
	}
	return &tmps
}

func (c TurnkeyMessage) View(parmat SrarchMessage) *TurnkeyMessage {
	var tmps = TurnkeyMessage{}

	sqlstring := "SELECT MESSAGE_TYPE,SUBSTRING(INVOICE_IDENTIFIER, 6, 10) InvoiceNumber,SUBSTRING(INVOICE_IDENTIFIER, 16, 8) InvoiceDate,"
	sqlstring += "FROM_PARTY_ID,TO_PARTY_ID, SUBSTRING(MESSAGE_DTS,1,8) ReceiveDate, SUBSTRING(MESSAGE_DTS,9,6) ReceiveTime, STATUS,IN_OUT_BOUND"
	sqlstring += " FROM TURNKEY_MESSAGE_LOG"
	sqlwhere := ""
	if parmat.Message_type != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "MESSAGE_TYPE='" + parmat.Message_type + "'"
	}
	if parmat.InvoiceNumber != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(INVOICE_IDENTIFIER, 6, LEN(INVOICE_IDENTIFIER)-13)='" + parmat.InvoiceNumber + "'"
	}
	if parmat.InvoiceDate != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(INVOICE_IDENTIFIER, LEN(INVOICE_IDENTIFIER)-7,8)='" + parmat.InvoiceDate + "'"
	}
	if parmat.ReceiveDate != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "SUBSTRING(MESSAGE_DTS, 1, 8)='" + parmat.ReceiveDate + "'"
	}
	if parmat.Status != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "STATUS IN ('" + parmat.Status + "')"
	}
	if parmat.InOutBound != "" {
		if sqlwhere != "" {
			sqlwhere += " AND "
		}
		sqlwhere += "IN_OUT_BOUND='" + parmat.InOutBound + "'"
	}

	if sqlwhere != "" {
		sqlstring += " WHERE " + sqlwhere
	}
	//fmt.Println(sqlstring)
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring)
	var Message_type, InvoiceNumber, InvoiceDate, ReceiveBan, SendBan, ReceiveDate, ReceiveTime, Status, InOutBound sql.NullString
	err := row.Scan(&Message_type, &InvoiceNumber, &InvoiceDate, &ReceiveBan, &SendBan, &ReceiveDate, &ReceiveTime, &Status, &InOutBound)
	if err != nil {
		fmt.Println(err)
	} else {
		tmps = TurnkeyMessage{Message_type.String, InvoiceNumber.String, InvoiceDate.String, ReceiveBan.String, SendBan.String, ReceiveDate.String, ReceiveTime.String, Status.String, InOutBound.String}
	}
	//fmt.Println(tmps)
	return &tmps
}
func (c TurnkeyMessage) A0302s(ReceiveDate string) *[]TurnkeyMessage {
	tmps := []TurnkeyMessage{}
	sqlstring := "SELECT MESSAGE_TYPE, FROM_PARTY_ID, TO_PARTY_ID, MESSAGE_DTS, STATUS,IN_OUT_BOUND,"
	sqlstring += "(SELECT INVOICE_IDENTIFIER FROM [dbo].[TURNKEY_MESSAGE_LOG] WHERE MESSAGE_TYPE='A0101' AND STATUS='C' AND IN_OUT_BOUND='O' AND SUBSTRING(INVOICE_IDENTIFIER, 6, 10)=SUBSTRING(db1.INVOICE_IDENTIFIER, 6, 10)) INVOICE_IDENTIFIER "
	sqlstring += "FROM [dbo].[TURNKEY_MESSAGE_LOG] db1 "
	sqlstring += "WHERE db1.MESSAGE_TYPE = 'A0301' AND STATUS='G' AND IN_OUT_BOUND='I' AND SUBSTRING(MESSAGE_DTS, 1, 8)=$1 AND SUBSTRING(db1.INVOICE_IDENTIFIER, 6, 10) NOT IN(SELECT SUBSTRING(INVOICE_IDENTIFIER, 6, 10) FROM [dbo].[TURNKEY_MESSAGE_LOG] WHERE MESSAGE_TYPE='A0302' AND STATUS='C' AND IN_OUT_BOUND='O')"
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, ReceiveDate)
	for rows.Next() {
		var message_type, from_party_id, to_party_id, message_dts, status, in_out_bound, invoice_identifier string
		err := rows.Scan(&message_type, &from_party_id, &to_party_id, &message_dts, &status, &in_out_bound, &invoice_identifier)
		if err != nil {
			fmt.Println(err)
		} else {
			Message_type := message_type
			inlen := len(invoice_identifier)
			inst := inlen - 8
			InvoiceNumber := invoice_identifier[5:inst]
			InvoiceDate := invoice_identifier[inst:inlen]
			fmt.Println("InvoiceNumber:", invoice_identifier[5:inst])
			fmt.Println("InvoiceDate:", invoice_identifier[inst:inlen])
			ReceiveBan := to_party_id
			SendBan := from_party_id
			ReceiveDate := message_dts[0:8]
			ReceiveTime := message_dts[8:10] + ":" + message_dts[10:12] + ":" + message_dts[12:14]
			Status := status
			InOutBound := in_out_bound
			tmp := TurnkeyMessage{Message_type, InvoiceNumber, InvoiceDate, ReceiveBan, SendBan, ReceiveDate, ReceiveTime, Status, InOutBound}
			tmps = append(tmps, tmp)
		}
	}
	return &tmps
}
func (c TurnkeyMessage) A0202s(ReceiveDate string) *[]TurnkeyMessage {
	tmps := []TurnkeyMessage{}
	sqlstring := "SELECT MESSAGE_TYPE, FROM_PARTY_ID, TO_PARTY_ID, MESSAGE_DTS, STATUS,IN_OUT_BOUND,"
	sqlstring += "(SELECT INVOICE_IDENTIFIER FROM [dbo].[TURNKEY_MESSAGE_LOG] WHERE MESSAGE_TYPE='A0101' AND STATUS='G' AND IN_OUT_BOUND='I' AND SUBSTRING(INVOICE_IDENTIFIER, 6, 10)=SUBSTRING(db1.INVOICE_IDENTIFIER, 6, 10)) INVOICE_IDENTIFIER "
	sqlstring += "FROM [dbo].[TURNKEY_MESSAGE_LOG] db1 "
	sqlstring += "WHERE db1.MESSAGE_TYPE = 'A0201' AND STATUS='G' AND IN_OUT_BOUND='I' AND SUBSTRING(MESSAGE_DTS, 1, 8)=$1 AND SUBSTRING(db1.INVOICE_IDENTIFIER, 6, 10) NOT IN(SELECT SUBSTRING(INVOICE_IDENTIFIER, 6, 10) FROM [dbo].[TURNKEY_MESSAGE_LOG] WHERE MESSAGE_TYPE='A0202' AND STATUS='C' AND IN_OUT_BOUND='O')"
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	rows, _ := db.Query(sqlstring, ReceiveDate)
	for rows.Next() {
		var message_type, from_party_id, to_party_id, message_dts, status, in_out_bound, invoice_identifier string
		err := rows.Scan(&message_type, &from_party_id, &to_party_id, &message_dts, &status, &in_out_bound, &invoice_identifier)
		if err != nil {
			fmt.Println(err)
		} else {
			Message_type := message_type
			inlen := len(invoice_identifier)
			inst := inlen - 8
			InvoiceNumber := invoice_identifier[5:inst]
			InvoiceDate := invoice_identifier[inst:inlen]
			ReceiveBan := to_party_id
			SendBan := from_party_id
			ReceiveDate := message_dts[0:8]
			ReceiveTime := message_dts[8:10] + ":" + message_dts[10:12] + ":" + message_dts[12:14]
			Status := status
			InOutBound := in_out_bound
			tmp := TurnkeyMessage{Message_type, InvoiceNumber, InvoiceDate, ReceiveBan, SendBan, ReceiveDate, ReceiveTime, Status, InOutBound}
			tmps = append(tmps, tmp)
		}
	}
	return &tmps
}
func InvoiceRepeat(mig, invoice string) string {
	errmsg := "發票:" + invoice + "已經上傳過，請勿重複傳送!!!!"
	sqlstring := "SELECT COUNT(*) FROM TURNKEY_MESSAGE_LOG WHERE MESSAGE_TYPE=$1 AND STATUS='G' AND SUBSTRING(INVOICE_IDENTIFIER, 6, 10)=$2"
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	row := db.QueryRow(sqlstring, mig, invoice)
	tmp := 0
	err := row.Scan(&tmp)
	if err == nil && tmp == 0 {
		errmsg = ""
	}
	return errmsg
}

func InvoiceInsert(mig, invoice string) string {
	errmsg := mig + "-發票:" + invoice + "已經上傳失敗!!!!"
	sqlstring := "INSERT INTO User_Defaul_Uploca (in_mig,in_no) VALUES($1,$2)"
	db, _ := sql.Open("mssql", Tkconnection)
	defer db.Close()
	row, _ := db.Exec(sqlstring, mig, invoice)
	if counts, _ := row.RowsAffected(); counts > 0 {
		errmsg = ""
	}
	return errmsg
}

/*ProcessResult--------------------------*/
type ProcessResult struct {
	RoutingInfo RoutingInfo `xml:"RoutingInfo"`
	MessageInfo Info        `xml:"MessageInfo"`
	Result      Result      `xml:"Result"`
}

//RoutingInfo----------------------------
type RoutingInfo struct {
	From    From    `xml:"From"`
	FromVAC FromVAC `xml:"FromVAC"`
	To      To      `xml:"To"`
	ToVAC   ToVAC   `xml:"ToVAC"`
}
type Result struct {
	Info TInfo `xml:"Info"`
}

type TInfo struct {
	Code        string `xml:"Code"`
	Description string `xml:"Description"`
	Parameter0  string `xml:"Parameter0"`
}

/*SummaryResult--------------------------*/
type SummaryResult struct {
	RoutingInfo RoutingInfo `xml:"RoutingInfo"`
	DetailList  DetailList  `xml:"DetailList"`
}

type From struct {
	PartyId string `xml:"PartyId"`
}

type FromVAC struct {
	RoutingId string `xml:"RoutingId"`
}
type To struct {
	PartyId string `xml:"RoutingInfo"`
}
type ToVAC struct {
	RoutingId string `xml:"RoutingInfo"`
}

//DetailList----------------------------------
type DetailList struct {
	Message []Message `xml:"Message"`
}

type Message struct {
	Info       Info       `xml:"Info"`
	ResultType ResultType `xml:"ResultType"`
}

type Info struct {
	Id          string `xml:"Id"`
	Size        string `xml:"Size"`
	MessageType string `xml:"MessageType"`
	Service     string `xml:"Service"`
	Action      string `xml:"Action"`
}

type ResultType struct {
	Total  Total  `xml:"Total"`
	Good   Good   `xml:"Good"`
	Failed Failed `xml:"Failed"`
}

//Total------------------------------
type Total struct {
	ResultDetailType ResultDetailType `xml:"ResultDetailType"`
}

//Good------------------------------
type Good struct {
	ResultDetailType ResultDetailType `xml:"ResultDetailType"`
}

//Failed------------------------------
type Failed struct {
	ResultDetailType ResultDetailType `xml:"ResultDetailType"`
}

type ResultDetailType struct {
	Count    int32    `xml:"Count"`
	Invoices Invoices `xml:"Invoices"`
}
type Invoices struct {
	Invoice []Invoice `xml:"Invoice"`
}
type Invoice struct {
	ReferenceNumber string `xml:"ReferenceNumber"`
	InvoiceDate     string `xml:"InvoiceDate"`
}
