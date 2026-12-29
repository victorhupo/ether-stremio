package livetv

// keyGreen makes the green areas of src transparent. src holds straight RGBA
// pixels; dst receives them premultiplied. The editor's preview uses the same
// numbers (web/src/pages/livetv/onair/green-key.ts).
func keyGreen(dst, src []byte) {
	for i := 0; i+3 < len(src) && i+3 < len(dst); i += 4 {
		r, g, b, a := int(src[i]), int(src[i+1]), int(src[i+2]), int(src[i+3])
		if excess := g - max(r, b); excess > 16 {
			key := min((excess-16)*255/32, (excess*255/g-77)*5, 255)
			if key > 0 {
				g -= excess * min(255, 2*key) / 255
				a = a * (255 - key) / 255
				if a < 12 {
					a = 0
				}
			}
		}
		if a == 255 {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(r), byte(g), byte(b), 255
			continue
		}
		dst[i], dst[i+1], dst[i+2], dst[i+3] = byte(r*a/255), byte(g*a/255), byte(b*a/255), byte(a)
	}
}
