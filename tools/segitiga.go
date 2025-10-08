package tools

import ()

func Perkalian(a, b int) int {
	Hasil := a * b
	return Hasil
}

func LuasDanHasil(a float64) (float64, float64) {

	luasPersegi := a * a
	KelilingPersegi := 4 * a

	return luasPersegi, KelilingPersegi
}
