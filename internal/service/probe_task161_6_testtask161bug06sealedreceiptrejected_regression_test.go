package service
import ("context"; "testing"; "task161-emergencycast/internal/model")
func TestTask161Bug06SealedReceiptRejected(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); app.Drill.Complete(ctx,d.ID); app.Drill.Seal(ctx,d.ID); if _,err:=app.Receipt.Write(ctx,d.ID,1,model.ReceiptAck,"","late"); err==nil {t.Fatal("sealed receipt accepted")} }
