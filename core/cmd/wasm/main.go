//go:build js && wasm

package main

import (
	"math"
	"syscall/js"

	"cung-duong/core"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("planDay", js.FuncOf(planDayJS))
	js.Global().Set("__cungDuongCore", api)
	// Giữ goroutine chính sống để nhận các lệnh gọi từ trình duyệt.
	select {}
}

func planDayJS(_ js.Value, args []js.Value) any {
	if len(args) < 1 || args[0].Type() != js.TypeObject || args[0].IsNull() {
		return makeErrorJS("BAD_ROUTE")
	}
	inObj := args[0]
	input, errCode := parsePlanInput(inObj)
	if errCode != "" {
		return makeErrorJS(errCode)
	}

	res := core.PlanDay(input)
	if !res.OK || res.Plan == nil {
		return makeErrorJS(res.Error)
	}
	return makePlanResultJS(res.Plan)
}

func parsePlanInput(obj js.Value) (core.PlanInput, string) {
	var in core.PlanInput
	dateVal := obj.Get("date")
	if dateVal.Type() != js.TypeString {
		return in, "BAD_DATE"
	}
	in.Date = dateVal.String()

	departVal := obj.Get("departMinute")
	if departVal.Type() != js.TypeNumber {
		return in, "BAD_DATE"
	}
	in.DepartMinute = departVal.Float()

	speedVal := obj.Get("speedKmh")
	if speedVal.Type() != js.TypeNumber {
		return in, "BAD_SPEED"
	}
	in.SpeedKmh = speedVal.Float()

	routeVal := obj.Get("route")
	if routeVal.Type() != js.TypeObject || routeVal.IsNull() {
		return in, "BAD_ROUTE"
	}
	routeLen := routeVal.Length()
	in.Route = make([]core.RoutePoint, routeLen)
	for i := 0; i < routeLen; i++ {
		item := routeVal.Index(i)
		if item.Type() != js.TypeObject || item.IsNull() {
			return in, "BAD_ROUTE"
		}
		in.Route[i] = core.RoutePoint{
			Km:        readFloat(item, "km"),
			Lat:       readFloat(item, "lat"),
			Lon:       readFloat(item, "lon"),
			Elevation: readFloat(item, "elevation"),
		}
	}

	restsVal := obj.Get("rests")
	if restsVal.Type() == js.TypeObject && !restsVal.IsNull() {
		restLen := restsVal.Length()
		in.Rests = make([]core.RestStop, restLen)
		for i := 0; i < restLen; i++ {
			item := restsVal.Index(i)
			if item.Type() != js.TypeObject || item.IsNull() {
				return in, "BAD_REST"
			}
			in.Rests[i] = core.RestStop{
				Km:      readFloat(item, "km"),
				Minutes: readFloat(item, "minutes"),
			}
		}
	}

	return in, ""
}

func readFloat(obj js.Value, key string) float64 {
	v := obj.Get(key)
	if v.Type() != js.TypeNumber {
		return math.NaN()
	}
	return v.Float()
}

func makeErrorJS(code string) js.Value {
	out := js.Global().Get("Object").New()
	out.Set("ok", false)
	out.Set("error", code)
	return out
}

func makePlanResultJS(plan *core.Plan) js.Value {
	arr := js.Global().Get("Array").New(len(plan.Passings))
	for i, p := range plan.Passings {
		item := js.Global().Get("Object").New()
		item.Set("km", p.Km)
		item.Set("minute", p.Minute)
		item.Set("sunriseMinute", p.SunriseMinute)
		item.Set("sunsetMinute", p.SunsetMinute)
		item.Set("isDark", p.IsDark)
		arr.SetIndex(i, item)
	}

	planObj := js.Global().Get("Object").New()
	planObj.Set("passings", arr)
	planObj.Set("arriveMinute", plan.ArriveMinute)
	planObj.Set("darkKm", plan.DarkKm)
	if plan.LatestDepartMinute == nil {
		planObj.Set("latestDepartMinute", js.Null())
	} else {
		planObj.Set("latestDepartMinute", *plan.LatestDepartMinute)
	}

	out := js.Global().Get("Object").New()
	out.Set("ok", true)
	out.Set("plan", planObj)
	return out
}
