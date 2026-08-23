package service
import ("context"; "testing")
func TestTask161Bug08RunningCanComplete(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); if _,err:=app.Drill.Complete(ctx,d.ID); err!=nil {t.Fatalf("complete: %v",err)} }
