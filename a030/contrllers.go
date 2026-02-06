package a030

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"erptoturnkey-4.1/turnkey"
	"fmt"
	"io/ioutil"
	//"strings"
)

//測試資料 整批上傳
func A0301S(date, rejectReason string) string {
	errmsg := ""
	var param = turnkey.SrarchMessage{"A0101", "VW63307502", "", date, "G", "I"}
	var data = turnkey.TurnkeyMessage{}
	results := data.Views(param)
	for _, tmp := range *results {
		errmsg += A0301(tmp, rejectReason)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

//個別上傳========================================
func A0301(c turnkey.TurnkeyMessage, rejecteason string) string {
	Mig := "A0301"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	ReceiveDate, ReceiveTime := common.GetCurrentTime()
	rejectInvoice := RejectInvoice{Head, Head1, Head2, common.InvoiceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), ReceiveDate, ReceiveTime, rejecteason}
	errmsg := rejectInvoice.Checked()
	if string(rejectInvoice.RejectInvoiceNumber) != "" && errmsg == "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(rejectInvoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		fsname := Mig + "-" + c.InvoiceNumber + ".xml"
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

//整批上傳
func A0302S(date string) string {
	errmsg := ""
	//var param = turnkey.SrarchMessage{"A0301", "", "", date, "G", "I"}
	var data = turnkey.TurnkeyMessage{}
	results := data.A0302s(date)
	for _, tmp := range *results {
		errmsg += A0302(tmp)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
func A0302(c turnkey.TurnkeyMessage) string {
	Mig := "A0302"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	ReceiveDate, ReceiveTime := common.GetCurrentTime()
	rejectInvoiceConfirm := RejectInvoiceConfirm{Head, Head1, Head2, common.InvoiceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), ReceiveDate, ReceiveTime}
	errmsg := rejectInvoiceConfirm.Checked()
	if string(rejectInvoiceConfirm.RejectInvoiceNumber) != "" && errmsg == "" {
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(rejectInvoiceConfirm); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		fsname := Mig + "-" + c.InvoiceNumber + ".xml"
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}
