package service
import ("context"; "testing"; "task161-emergencycast/internal/model")
func TestTask161Bug10ReviewReceiptCounts(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); app.Receipt.Write(ctx,d.ID,1,model.ReceiptAck,"",""); app.Drill.Complete(ctx,d.ID); r,err:=app.Review.Build(ctx,d.ID); if err!=nil {t.Fatal(err)}; if r.AckCount!=1||r.NackCount!=0||r.TimeoutCount!=0 {t.Fatalf("review=%#v",r)} }
