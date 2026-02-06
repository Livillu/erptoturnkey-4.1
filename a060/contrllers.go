package a060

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
func A0601S(date, rejectReason string) string {
	errmsg := ""
	var param = turnkey.SrarchMessage{"A0101", "", "", date, "G", "I"}
	var data = turnkey.TurnkeyMessage{}
	results := data.Views(param)
	for _, tmp := range *results {
		errmsg += A0601(tmp, rejectReason)
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

//個別上傳========================================
func A0601(c turnkey.TurnkeyMessage, rejectreason string) string {
	Mig = "A0601"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	rejectInvoice := RejectInvoice{Head, Head1, Head2, common.InvoiceNumberType(c.InvoiceNumber), common.DateType(c.InvoiceDate), common.BAN(c.ReceiveBan), common.BAN(c.SendBan), common.DateType(c.ReceiveDate), common.TimeType(c.ReceiveTime), rejectreason}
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
