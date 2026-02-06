package e042

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"fmt"
	//"erptoturnkey-4.1/turnkey"
	"io/ioutil"
	//"strings"
)

//整批上傳===============================================================
//"TI003=開立日期 TI019=確認碼 TI014=發票編號 TI013='2'企業用戶
//
func E0402(Mban, Tban common.BAN, InvoiceType common.InvoiceTypeEnum, YearMonth, InvoiceTrack, InvoiceBeginNo, InvoiceEndNo string) string {
	errmsg := ""
	Mig := "E0402"
	Head1 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
	Head := "http://www.w3.org/2001/XMLSchema-instance"
	Head2 := "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
	var branchTrackBlank = BranchTrackBlank{}
	var main = Main{}
	var details = Details{}
	branchTrackBlank.Head1 = Head1
	branchTrackBlank.Head = Head
	branchTrackBlank.Head2 = Head2
	main.HeadBan = Mban
	main.BranchBan = Tban
	main.InvoiceType = InvoiceType
	main.YearMonth = YearMonth
	main.InvoiceTrack = InvoiceTrack
	errmsg += main.Checked()
	if string(main.HeadBan) != "" && errmsg == "" {
		var branchTrackBlankItem = BranchTrackBlankItem{InvoiceBeginNo, InvoiceEndNo}
		errmsg += branchTrackBlankItem.Checked()
		details.BranchTrackBlankItem = append(details.BranchTrackBlankItem, branchTrackBlankItem)
		branchTrackBlank.Main = main
		branchTrackBlank.Details = details
		fsname := Mig + "-" + YearMonth + "-" + string(Mban) + ".xml"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(branchTrackBlank); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" && errmsg == "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else if migpath == "" {
			errmsg += "路徑不存在!!!!!"
		}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
