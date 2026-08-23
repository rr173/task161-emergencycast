package service
import ("context"; "testing"; "task161-emergencycast/internal/model")
func TestTask161Bug09PlanKeepsDeliveredDecisions(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); ds,_,err:=app.Drill.Plan(ctx,d.ID); if err!=nil {t.Fatal(err)}; if len(ds)!=1||ds[0].Action!=model.ActionDeliver {t.Fatalf("plan=%#v",ds)} }
