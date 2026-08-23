package service
import ("context"; "testing")
func TestTask161Bug05RetiredTemplateBlocked(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Template.Retire(ctx,d.TemplateID); if _,err:=app.Drill.Create(ctx,"R-D","d",d.TemplateID,"zh",80,nil); err==nil {t.Fatal("retired template accepted")} }
