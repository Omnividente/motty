package workbench

import (
 "context"
 "fmt"
 "testing"
 "time"
 "github.com/vivaui/viva/components"
 "github.com/vivaui/viva/gfx"
 "github.com/vivaui/viva/headless"
 "motty/internal/i18n"
 "motty/internal/remotetools"
)

func TestDotD01HeadlessCoordinates(t *testing.T) {
 for _,lang:=range []i18n.Language{i18n.English,i18n.Chinese,i18n.TraditionalChinese,i18n.Russian} {
  for _,offset:=range []int{-2,-1,0,1,2,3,4,5,12} {
   t.Run(fmt.Sprintf("%s/%+d",lang.String(),offset),func(t *testing.T){
    st,_,_,_:=liveSession(t)
    st.setAppearance(appearanceDark)
    st.setLanguage(lang)
    source,_:=st.sessionByIDPointer(st.activeSessionID)
    w:=&remoteToolsWindow{owner:st,connection:source.conn,mode:remoteModeContainers}
    w.ctx,w.cancel=context.WithCancel(context.Background())
    w.session.ID=source.ID; w.bind(st,source);w.ui.remoteWindow=w;w.syncWindow()
    w.ui.modal=modalRemoteTools
    w.ui.remote=remoteToolsView{session:source.ID,mode:remoteModeContainers,tab:remoteContainers,collectedAt:time.Unix(100,0),containers:[]remotetools.Container{
      {ID:"abc123456789",Name:"web",State:"running"},{ID:"def123456789",Name:"db",State:"exited"},{ID:"123456789abc",Name:"api",State:"restarting"},{ID:"23456789abcd",Name:"worker",State:"paused"},{ID:"3456789abcde",Name:"cache",State:"dead"},
    }}
    w.ui.rebuildRemoteRows()
    v:=&w.ui.remote
    if len(v.rows)!=5 {t.Fatalf("rows=%d",len(v.rows))}
    first,previous:=v.rows[0].key,v.rows[1].key
    v.selected=previous
    v.checkedKeys=map[string]bool{first:true}
    var c gfx.Canvas
    sess,err:=headless.Open(w.configWithBounds(1040,720,nil),&c,headless.Options{Scale:1,ReferenceText:true})
    if err!=nil {t.Fatal(err)}
    defer sess.Close()
    if err=sess.Frame();err!=nil {t.Fatal(err)}
    headID:=remoteTableHeaderID(remoteContainers,0)
    head,ok:=c.HitBounds(headID); if !ok{t.Fatal("missing header")}
    var row gfx.Hit
    for _,h:=range c.Hits(){if h.Role==gfx.RoleOption && h.PosInSet==1 && !h.IsLabel && h.Bounds.Width>200 && h.Bounds.Y>=head.Y {row=h;break}}
    if row.Bounds.Height==0 {for _,h:=range c.Hits(){if h.Bounds.X<100 && h.Bounds.Y>=head.Y && h.Bounds.Y<head.Y+60 {t.Logf("nearby hit: %+v",h)}};t.Fatal("no row geometry")}
    x:=head.X+head.Width/2;y:=row.Bounds.Y+float32(offset)
    order:=v.tableSort(); if v.selected!=previous||previous==first||order.Direction!=components.TableSortNone {t.Fatalf("uncontrolled initial state order=%v selected=%q",order,v.selected)}
    hit,_:=sess.Driver().HitTest(x,y)
    if err=sess.Click(x,y);err!=nil{t.Fatal(err)};if err=sess.Frame();err!=nil {t.Fatal(err)}
    after:=v.tableSort()
    t.Logf("xy=(%.1f,%.1f) headY/H %.1f/%.1f rowY/H %.1f/%.1f hit=%v head=%v row=%v sort=%v→%v selected=%s→%s first=%s",x,y,head.Y,head.Height,row.Bounds.Y,row.Bounds.Height,hit,headID,row.ID,order,after,previous,v.selected,first)
    if offset<=-2 && (after!=order.Toggle(0)||v.selected!=previous){t.Errorf("header control: expected one sort, selection preserved")}
    if offset>=0 && (after!=order||v.selected!=first){t.Errorf("row coordinate: expected exclusively first-row selection")}
   })
  }
 }
}
