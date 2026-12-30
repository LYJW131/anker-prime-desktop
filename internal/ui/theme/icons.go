package theme

import "github.com/egoist/mygo/ui"

func strokeIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

func fluentIcon(d string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><path fill="currentColor" d="` + d + `"/></svg>`))
}

// Standard platform symbols (Fluent UI System Icons, MIT).
var (
	IcSettings = fluentIcon("M1.91099 7.38266C2.28028 6.24053 2.88863 5.19213 3.69133 4.30364C3.82707 4.15339 4.04002 4.09984 4.23069 4.16802L6.14897 4.85392C6.66905 5.03977 7.24131 4.76883 7.42716 4.24875C7.44544 4.19762 7.45952 4.14507 7.46925 4.09173L7.83471 2.08573C7.87104 1.88627 8.02422 1.7285 8.22251 1.6863C8.8027 1.5628 9.39758 1.5 10.0003 1.5C10.6026 1.5 11.1971 1.56273 11.7769 1.68607C11.9752 1.72824 12.1284 1.88591 12.1648 2.08529L12.5313 4.09165C12.6303 4.63497 13.1511 4.9951 13.6944 4.89601C13.7479 4.88627 13.8004 4.87219 13.8515 4.85395L15.7698 4.16802C15.9605 4.09984 16.1734 4.15339 16.3092 4.30364C17.1119 5.19213 17.7202 6.24053 18.0895 7.38266C18.1518 7.57534 18.0918 7.78658 17.9374 7.91764L16.3825 9.23773C15.9615 9.5952 15.9101 10.2263 16.2675 10.6473C16.3027 10.6887 16.3411 10.7271 16.3825 10.7623L17.9374 12.0824C18.0918 12.2134 18.1518 12.4247 18.0895 12.6173C17.7202 13.7595 17.1119 14.8079 16.3092 15.6964C16.1734 15.8466 15.9605 15.9002 15.7698 15.832L13.8515 15.1461C13.3315 14.9602 12.7592 15.2312 12.5733 15.7512C12.5551 15.8024 12.541 15.8549 12.5312 15.9085L12.1648 17.9147C12.1284 18.1141 11.9752 18.2718 11.7769 18.3139C11.1971 18.4373 10.6026 18.5 10.0003 18.5C9.39758 18.5 8.8027 18.4372 8.22251 18.3137C8.02422 18.2715 7.87104 18.1137 7.83471 17.9143L7.46926 15.9084C7.37018 15.365 6.8494 15.0049 6.30608 15.104C6.25265 15.1137 6.20011 15.1278 6.14906 15.1461L4.23069 15.832C4.04002 15.9002 3.82707 15.8466 3.69133 15.6964C2.88863 14.8079 2.28028 13.7595 1.91099 12.6173C1.84869 12.4247 1.90876 12.2134 2.06313 12.0824L3.61798 10.7623C4.03897 10.4048 4.09046 9.77373 3.73299 9.35274C3.69784 9.31135 3.65937 9.27288 3.618 9.23775L2.06313 7.91764C1.90876 7.78658 1.84869 7.57534 1.91099 7.38266ZM8.00026 10C8.00026 11.1046 8.89569 12 10.0003 12C11.1048 12 12.0003 11.1046 12.0003 10C12.0003 8.89543 11.1048 8 10.0003 8C8.89569 8 8.00026 8.89543 8.00026 10Z")
	IcSidebar  = fluentIcon("M15 4C16.6569 4 18 5.34315 18 7V13C18 14.6569 16.6569 16 15 16H5C3.34315 16 2 14.6569 2 13V7C2 5.34315 3.34315 4 5 4H15ZM8.5 15H15C16.1046 15 17 14.1046 17 13V7C17 5.89543 16.1046 5 15 5H8.5V15ZM5 5C3.89543 5 3 5.89543 3 7V13C3 14.1046 3.89543 15 5 15H7.5V5H5Z")
)

// Application 16×16 stroke icons with uniform 1.6px round strokes.
var (
	IcOverview  = strokeIcon(`<rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="9" y="2.5" width="4.5" height="4.5" rx="1"/><rect x="2.5" y="9" width="4.5" height="4.5" rx="1"/><rect x="9" y="9" width="4.5" height="4.5" rx="1"/>`)
	IcCharger   = strokeIcon(`<rect x="3.5" y="4.5" width="9" height="9" rx="2"/><path d="M6 4.5V2M10 4.5V2M8.6 6.8 7 9.2h2l-1.6 2.4"/>`)
	IcPowerBank = strokeIcon(`<rect x="2" y="4.5" width="10.5" height="7" rx="1.6"/><path d="M14.2 7v2"/><path d="M4.4 7v2M6.6 7v2" stroke-width="1.8"/>`)
	IcCover     = strokeIcon(`<rect x="2.5" y="2.5" width="11" height="11" rx="2"/><circle cx="6" cy="6.2" r="1.1"/><path d="m3 12 3.4-3.4 2.2 2.2 1.6-1.6L13 12"/>`)
	IcBolt      = strokeIcon(`<path d="M9 1.8 4 9h3.6L6.8 14.2 12 6.8H8.3z" fill="currentColor" stroke-width="1"/>`)
	IcCheck     = strokeIcon(`<path d="M3.5 8.3 6.6 11.4 12.5 4.8"/>`)
	IcCross     = strokeIcon(`<path d="M4.5 4.5l7 7M11.5 4.5l-7 7"/>`)
	IcWarn      = strokeIcon(`<path d="M8 4v4.7M8 11.4h.01"/>`)
	IcPlus      = strokeIcon(`<path d="M8 3v10M3 8h10"/>`)
	IcUp        = strokeIcon(`<path d="M4.5 9.5 8 6l3.5 3.5"/>`)
	IcDown      = strokeIcon(`<path d="M4.5 6.5 8 10l3.5-3.5"/>`)
	IcChevronR  = strokeIcon(`<path d="M6.2 4.2 10 8l-3.8 3.8"/>`)
	IcArrowIn   = strokeIcon(`<path d="M8 2.7v8M4.7 7.7 8 11l3.3-3.3M3.5 13.5h9"/>`)
	IcArrowOut  = strokeIcon(`<path d="M8 11.3v-8M4.7 6.3 8 3l3.3 3.3M3.5 13.5h9"/>`)
	IcBluetooth = strokeIcon(`<path d="m4.5 5 7 6-3.5 3V2l3.5 3-7 6"/>`)
	IcSync      = strokeIcon(`<path d="M3 8a5 5 0 0 1 9-3M13 8a5 5 0 0 1-9 3M12 2v3h-3M4 14v-3h3"/>`)
	IcClock     = strokeIcon(`<circle cx="8" cy="8" r="5.5"/><path d="M8 5v3.2l2 1.3"/>`)
	IcThermo    = strokeIcon(`<path d="M6.5 9.3V3.5a1.5 1.5 0 0 1 3 0v5.8a2.8 2.8 0 1 1-3 0z"/><path d="M8 7v3.5"/>`)
	IcHeart     = strokeIcon(`<path d="M8 13.2S2.5 10 2.5 6.2A2.8 2.8 0 0 1 8 5a2.8 2.8 0 0 1 5.5 1.2C13.5 10 8 13.2 8 13.2z"/>`)
	IcSun       = strokeIcon(`<circle cx="8" cy="8" r="2.6"/><path d="M8 1.8v1.4M8 12.8v1.4M1.8 8h1.4M12.8 8h1.4M3.6 3.6l1 1M11.4 11.4l1 1M3.6 12.4l1-1M11.4 4.6l1-1"/>`)
	IcKey       = strokeIcon(`<circle cx="5.5" cy="10.5" r="3"/><path d="m7.6 8.4 5.4-5.4M11 5l1.6 1.6M9.6 6.4l1.2 1.2"/>`)
	IcTrash     = strokeIcon(`<path d="M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.6 8.5h5.8l.6-8.5"/>`)
	IcPencil    = strokeIcon(`<path d="M10.5 3 13 5.5 6 12.5H3.5V10z"/>`)
	IcMenuBar   = strokeIcon(`<rect x="1.8" y="3" width="12.4" height="10" rx="1.8"/><path d="M1.8 6h12.4"/>`)
	IcPanel     = strokeIcon(`<rect x="3" y="2" width="10" height="12" rx="2"/><path d="M5.5 5h5M5.5 8h5M5.5 11h3"/>`)
	IcCable     = strokeIcon(`<path d="M3 13.5V10a2 2 0 0 1 2-2h6a2 2 0 0 0 2-2V2.5"/><rect x="1.8" y="11.5" width="2.4" height="2.8" rx=".6"/><rect x="11.8" y="1.6" width="2.4" height="2.8" rx=".6"/>`)
	IcChip      = strokeIcon(`<rect x="4" y="4" width="8" height="8" rx="1.4"/><path d="M6.5 2v2M9.5 2v2M6.5 12v2M9.5 12v2M2 6.5h2M2 9.5h2M12 6.5h2M12 9.5h2"/>`)
	IcLaptop    = strokeIcon(`<rect x="3" y="3.5" width="10" height="7" rx="1"/><path d="M1.8 12.8h12.4"/>`)
	IcMore      = strokeIcon(`<circle cx="3.8" cy="8" r="1.1" fill="currentColor" stroke="none"/><circle cx="8" cy="8" r="1.1" fill="currentColor" stroke="none"/><circle cx="12.2" cy="8" r="1.1" fill="currentColor" stroke="none"/>`)
	IcEye       = strokeIcon(`<path d="M1.8 8s2.4-4 6.2-4 6.2 4 6.2 4-2.4 4-6.2 4-6.2-4-6.2-4z"/><circle cx="8" cy="8" r="1.8"/>`)
	IcEyeOff    = strokeIcon(`<path d="M2.2 2.2l11.6 11.6M6.5 4.2A6.5 6.5 0 0 1 8 4c3.8 0 6.2 4 6.2 4a11 11 0 0 1-2 2.4M4.1 5.6A11.3 11.3 0 0 0 1.8 8s2.4 4 6.2 4c1 0 1.9-.2 2.7-.6"/>`)
	IcRefresh   = strokeIcon(`<path d="M13 8a5 5 0 1 1-1.4-3.5L13 6M13 2.5V6H9.5"/>`)
)
