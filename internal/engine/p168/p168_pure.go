package p168

import (
	base "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-plantuml-wasm2go/internal/engine/p167"
	"math"
	"unsafe"
)

func Fn21(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Args_get(m, l0, l1)
	return a & 65535
}
func Fn22(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Args_sizes_get(m, l0, l1)
	return a & 65535
}
func Fn23(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_get(m, l0, l1)
	return a & 65535
}
func Fn24(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_sizes_get(m, l0, l1)
	return a & 65535
}
func Fn25(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	return a & 65535
}
func Fn26(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	return a & 65535
}
func Fn27(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, l1)
	return a & 65535
}
func Fn28(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	return a & 65535
}
func Fn29(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
func Fn30(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_readdir(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn32(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn34(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 0
	for {
		c = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a))))
		if c != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	d = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, a+0, l3)
	b = m.M
	return d & 65535
}
func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 0
	for {
		c = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a))))
		if c != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	d = m.Wasi_snapshot_preview1.Path_open(m, l0, l1, l2, a+0, l3, l4, l5, l6, l7)
	b = m.M
	return d & 65535
}
func Fn38(m *base.Module) {
	var a int32
	Fn25119(m)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn41(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = l0
	b = -1
	for {
		c = b + 1
		d = *(*int32)(unsafe.Add(e, uint32(a)))
		if d != 0 {
			a = a + 4
			b = c
			continue
		}
		break
		break
	}
	return c
}
func Fn45(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c int32
	a = 0
	for {
		c = int32(*(*uint8)(unsafe.Add(b, uint32(l1+a))))
		if c != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = a + 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	return
}
func Fn49(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = 0
	for {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
		if b != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var c, a, b, d int32
	c = l0 + -1
	a = l2
b:
	if a != 0 {
		goto c
	}
	return 0
a:
	return b
c:
	b = c + 1
	d = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if d != l1&255 {
		c = b
		a = a + -1
		goto b
	}
	goto a
	goto a
}
func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	Fn64(m, l0, l1, l2, 1, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn63(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn75(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, _consts[0])) = base.I64_extend_i32_u(l0)
	return
}
func Fn85(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, b int32
	d = base.I32_ctz(l0) & 31
	e = 4
	if uint32(e) < uint32(d) {
		a = d
	} else {
		a = e
	}
	f = int32(1) << (uint(a) % 32)
	g = Fn84(m, int32(int64(f)+int64(l1)), a)
	c = m.M
	if g != 0 {
		h = int32(int64(g) + int64(f))
		*(*int64)(unsafe.Add(c, uint32(h+-8))) = base.I64_extend_i32_u(l1)<<5 | base.I64_extend_i32_u(a)
		b = h
	} else {
		b = 0
	}
	if b != 0 {
	} else {
		*(*int32)(unsafe.Add(c, _consts[1])) = 48
	}
	return b
}
func Fn88(m *base.Module, l0 int32) {
	a := m.M
	var e int64
	var b, c, f, d, g, h, i, n, j, k, l, o int32
	if l0 == 0 {
	} else {
		e = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
		b = int32(1) << (uint(base.I32_wrap_i64(e)) % 32)
		c = l0 - b
		f = int32(int64(b)+int64(base.I32_wrap_i64(int64(uint64(e)>>5)))) + 4
		if uint32(b) < uint32(f) {
			d = f
		} else {
			d = b
		}
		g = 32 - base.I32_clz(d+-1)
		h = g&65535 + -3
		if 13 <= uint32(h) {
			j = 16
			k = 32 - base.I32_clz(int32(uint32(d+65539)>>(uint(j)%32))+-1)
			l = k & 65535 << 2
			o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
			*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k)&65535)%64))<<(uint(j)%32)+-4))) = o
			*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))) = c
		} else {
			i = h << 2
			n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
			*(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_s(g))%64))+-4))) = n
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))) = c
		}
	}
	return
}
func Fn92(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, _consts[1])) = a
		return -1
	}
	return 0
}
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	if l1 == 0 {
		goto a
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		return
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn96(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717320)
}
func Fn98(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717392)
}
func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717464)
}
func Fn102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717536)
}
func Fn104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717608)
}
func Fn106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717680)
}
func Fn108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717752)
}
func Fn110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	return base.B2i32(a == 83717824)
}
func Fn112(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var a int64
	a = 65535
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l1 & a
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = int64(uint64(l1)>>16) & a
	return
}
func Fn113(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
}
func Fn114(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	return b<<16 | c
}
func Fn116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6469) < 2)
}
func Fn124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6361) < 2)
}
func Fn125(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	Fn25600(m, 82493828, 1)
	a = m.M
	return
}
func Fn126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6361) < 110) & base.B2i32(uint32(a+-6469) < 4294967190)
}
func Fn161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6923) < 2)
}
func Fn162(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = b
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	Fn25600(m, 82494964, 2)
	a = m.M
	return
}
func Fn163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6933) < 2)
}
func Fn168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6358)
}
func Fn170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 198)
}
func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7245) < 2)
}
func Fn185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6473) < 2)
}
func Fn186(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = b
	*(*int32)(unsafe.Add(a, _consts[8])) = b
	Fn25600(m, 82496300, 2)
	a = m.M
	return
}
func Fn188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6487) < 2)
}
func Fn189(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	Fn25600(m, 82496572, 1)
	a = m.M
	return
}
func Fn191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6485) < 2)
}
func Fn200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6471) < 2)
}
func Fn201(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	Fn25600(m, 82497388, 1)
	a = m.M
	return
}
func Fn202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-225) < 2)
}
func Fn206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6356)
}
func Fn209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6937) < 2)
}
func Fn212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6929) < 2)
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
}
func Fn216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6355) < 6)
}
func Fn235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if b == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + l1
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - l1
	return
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4639) < 2)
}
func Fn261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7615) < 2)
}
func Fn263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6865) < 2)
}
func Fn264(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	Fn25600(m, 82502936, 1)
	a = m.M
	return
}
func Fn265(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7369) < 2)
}
func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6651) < 1158) & base.B2i32(uint32(a+-6865) < 4294967084) & base.B2i32(uint32(a+-7807) < 4294966356)
}
func Fn272(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 550)
}
func Fn273(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = b
	*(*int32)(unsafe.Add(a, _consts[15])) = b
	*(*int32)(unsafe.Add(a, _consts[16])) = b
	Fn25600(m, 82503544, 3)
	a = m.M
	return
}
func Fn278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4529) < 2)
}
func Fn282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4937) < 2)
}
func Fn286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-552) < 16)
}
func Fn287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4927) < 2)
}
func Fn290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4929) < 2)
}
func Fn295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5095) < 2)
}
func Fn300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4933) < 2)
}
func Fn303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7367) < 2)
}
func Fn304(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = b
	Fn25600(m, 82504860, 1)
	a = m.M
	return
}
func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4931) < 2)
}
func Fn309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7365) < 2)
}
func Fn310(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	Fn25600(m, 82505380, 1)
	a = m.M
	return
}
func Fn313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4925) < 2)
}
func Fn316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4921) < 2)
}
func Fn320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4527) < 2)
}
func Fn323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5093) < 2)
}
func Fn326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6779) < 2)
}
func Fn327(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = b
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	Fn25600(m, 82505408, 3)
	a = m.M
	return
}
func Fn330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4917) < 2)
}
func Fn333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4919) < 2)
}
func Fn337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4923) < 2)
}
func Fn339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4935) < 2)
}
func Fn342(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[22]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = b | 1
	Fn284(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-553) < 2)
}
func Fn348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-555) < 2)
}
func Fn350(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == 34) | base.B2i32(l1&-2 == 8220)
}
func Fn351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-557) < 2)
}
func Fn353(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == 95) | (base.B2i32(uint32(l1+-48) < 10) | base.B2i32(uint32(l1&-33+-65) < 26))
}
func Fn354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-559) < 2)
}
func Fn356(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l1 == 95) | base.B2i32(uint32(l1+-48) < 10)
}
func Fn357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-561) < 2)
}
func Fn360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-563) < 2)
}
func Fn363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-565) < 2)
}
func Fn366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 568)
}
func Fn367(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int32)(unsafe.Add(a, _consts[25])) = b
	Fn25600(m, 82507832, 3)
	a = m.M
	return
}
func Fn368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5303) < 2)
}
func Fn372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4523) < 2)
}
func Fn377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4571) < 2)
}
func Fn380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 520)
}
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5091) < 2)
}
func Fn385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6909) < 2)
}
func Fn386(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = b
	Fn25600(m, 82508200, 1)
	a = m.M
	return
}
func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3983) < 2)
}
func Fn392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6651) < 1158) & base.B2i32(uint32(a+-7807) < 4294966142)
}
func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4441) < 134) & base.B2i32(uint32(a+-4573) < 4294967182)
}
func Fn401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4573) < 2)
}
func Fn407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6651) < 2)
}
func Fn410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4444)
}
func Fn417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4442)
}
func Fn420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4452)
}
func Fn421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4446)
}
func Fn423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4454)
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4450)
}
func Fn429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4448)
}
func Fn431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4441) < 18)
}
func Fn435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4456)
}
func Fn442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6463) < 2)
}
func Fn447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5633) < 2)
}
func Fn448(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	Fn25600(m, 82511948, 1)
	a = m.M
	return
}
func Fn450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5235) < 2)
}
func Fn453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5637) < 2)
}
func Fn455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5651) < 2)
}
func Fn458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5629) < 2)
}
func Fn460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5635) < 2)
}
func Fn462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5617) < 2)
}
func Fn470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5575) < 2)
}
func Fn471(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = b
	Fn25600(m, 82513740, 1)
	a = m.M
	return
}
func Fn473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5161) < 2)
}
func Fn478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5639) < 2)
}
func Fn479(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	Fn25600(m, 82514252, 1)
	a = m.M
	return
}
func Fn481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5237) < 2)
}
func Fn484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5589) < 2)
}
func Fn485(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	Fn25600(m, 82514764, 1)
	a = m.M
	return
}
func Fn486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5223) < 2)
}
func Fn491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5619) < 2)
}
func Fn492(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, _consts[32])) = b
	*(*int32)(unsafe.Add(a, _consts[33])) = b
	Fn25600(m, 82515788, 3)
	a = m.M
	return
}
func Fn494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5229) < 2)
}
func Fn497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5231) < 2)
}
func Fn500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5233) < 2)
}
func Fn517(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[34]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = b | 1
	Fn503(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5507) < 2)
}
func Fn520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5139) < 2)
}
func Fn523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5141) < 2)
}
func Fn566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5503) < 2)
}
func Fn567(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = b
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b
	Fn25600(m, 82517612, 3)
	a = m.M
	return
}
func Fn570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5133) < 2)
}
func Fn574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5135) < 2)
}
func Fn577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5137) < 2)
}
func Fn587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5251) < 2)
}
func Fn588(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = b
	Fn25600(m, 82518132, 1)
	a = m.M
	return
}
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5123) < 2)
}
func Fn597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5579) < 2)
}
func Fn599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5167) < 2)
}
func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5169) < 2)
}
func Fn603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5171) < 2)
}
func Fn605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5173) < 2)
}
func Fn607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5175) < 2)
}
func Fn609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5177) < 2)
}
func Fn611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5179) < 2)
}
func Fn613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5615) < 2)
}
func Fn616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5581) < 2)
}
func Fn618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5181) < 2)
}
func Fn620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5183) < 2)
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5185) < 2)
}
func Fn624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5187) < 2)
}
func Fn633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5501) < 2)
}
func Fn637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5125) < 2)
}
func Fn641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5127) < 2)
}
func Fn643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5129) < 2)
}
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5131) < 2)
}
func Fn652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5521) < 2)
}
func Fn654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5631) < 2)
}
func Fn657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5517) < 2)
}
func Fn661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5595) < 2)
}
func Fn665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5643) < 2)
}
func Fn669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5641) < 2)
}
func Fn675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5499) < 2)
}
func Fn678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5577) < 2)
}
func Fn679(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	Fn25600(m, 82525636, 2)
	a = m.M
	return
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5163) < 2)
}
func Fn683(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5165) < 2)
}
func Fn694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5573) < 2)
}
func Fn697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5143) < 2)
}
func Fn699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5145) < 2)
}
func Fn701(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5147) < 2)
}
func Fn703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5149) < 2)
}
func Fn705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5151) < 2)
}
func Fn707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5153) < 2)
}
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5155) < 2)
}
func Fn711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5157) < 2)
}
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5159) < 2)
}
func Fn720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5523) < 2)
}
func Fn725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6465) < 2)
}
func Fn727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5647) < 2)
}
func Fn746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5525) < 2)
}
func Fn749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5599) < 2)
}
func Fn779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6379) < 2)
}
func Fn780(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	Fn25600(m, 82529804, 1)
	a = m.M
	return
}
func Fn804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5977) < 2)
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6405) < 2)
}
func Fn839(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[42]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = b | 1
	Fn820(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5585) < 2)
}
func Fn843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5191) < 2)
}
func Fn846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5209) < 2)
}
func Fn849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5211) < 2)
}
func Fn851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5213) < 2)
}
func Fn853(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5193) < 2)
}
func Fn856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5195) < 2)
}
func Fn859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5197) < 2)
}
func Fn862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5199) < 2)
}
func Fn864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5201) < 2)
}
func Fn867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5203) < 2)
}
func Fn869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5205) < 2)
}
func Fn872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5207) < 2)
}
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6371) < 2)
}
func Fn897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5645) < 2)
}
func Fn899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5513) < 2)
}
func Fn912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5597) < 2)
}
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6403) < 2)
}
func Fn926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6297) < 2)
}
func Fn929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6397) < 2)
}
func Fn946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6399) < 2)
}
func Fn957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6373) < 2)
}
func Fn960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6307) < 2)
}
func Fn964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6377) < 2)
}
func Fn965(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = b
	Fn25600(m, 82536516, 1)
	a = m.M
	return
}
func Fn968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6401) < 2)
}
func Fn1043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5593) < 2)
}
func Fn1044(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = b
	*(*int32)(unsafe.Add(a, _consts[45])) = b
	Fn25600(m, 82537540, 2)
	a = m.M
	return
}
func Fn1045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5225) < 2)
}
func Fn1047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5227) < 2)
}
func Fn1075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5587) < 2)
}
func Fn1077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5215) < 2)
}
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5217) < 2)
}
func Fn1082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5219) < 2)
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5221) < 2)
}
func Fn1090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6381) < 2)
}
func Fn1098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6375) < 2)
}
func Fn1127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6299) < 2)
}
func Fn1130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5239) < 2)
}
func Fn1133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5241) < 2)
}
func Fn1139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6301) < 2)
}
func Fn1158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6303) < 2)
}
func Fn1160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6305) < 2)
}
func Fn1164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5253) < 2)
}
func Fn1166(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5509) < 2)
}
func Fn1170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5255) < 2)
}
func Fn1171(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	Fn25600(m, 82541676, 2)
	a = m.M
	return
}
func Fn1172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5591) < 2)
}
func Fn1174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5511) < 2)
}
func Fn1180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6461) < 2)
}
func Fn1201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6475) < 2)
}
func Fn1205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6489) < 2)
}
func Fn1208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6491) < 2)
}
func Fn1221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5434)
}
func Fn1226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5434) < 48) & base.B2i32(uint32(a+-5480) < 4294967252)
}
func Fn1230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5474)
}
func Fn1232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5583) < 2)
}
func Fn1233(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[49])) = b
	Fn25600(m, 82546876, 1)
	a = m.M
	return
}
func Fn1235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5189) < 2)
}
func Fn1239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6185) < 2)
}
func Fn1246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5360)
}
func Fn1264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5432)
}
func Fn1269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6481) < 2)
}
func Fn1270(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = b
	Fn25600(m, 82547644, 1)
	a = m.M
	return
}
func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6477) < 2)
}
func Fn1290(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = b
	Fn25600(m, 82548412, 1)
	a = m.M
	return
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 150)
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6493) < 2)
}
func Fn1297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6479) < 2)
}
func Fn1300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 594)
}
func Fn1303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 598)
}
func Fn1306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 596)
}
func Fn1307(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	*(*int32)(unsafe.Add(a, _consts[53])) = b
	Fn25600(m, 82549796, 2)
	a = m.M
	return
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 636)
}
func Fn1312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 600)
}
func Fn1315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 652)
}
func Fn1317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5362) < 28) & base.B2i32(uint32(a+-5388) < 4294967272)
}
func Fn1319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5353) < 2)
}
func Fn1321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5400)
}
func Fn1323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5355) < 2)
}
func Fn1328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5328)
}
func Fn1330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5402)
}
func Fn1332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5404)
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5335) < 2)
}
func Fn1347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5351) < 2)
}
func Fn1350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5424)
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5374)
}
func Fn1356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5376)
}
func Fn1360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5333) < 2)
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5349) < 2)
}
func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5330) < 8)
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5331) < 2)
}
func Fn1372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5347) < 2)
}
func Fn1374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5346) < 12)
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5366)
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5416) < 6)
}
func Fn1387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5659) < 2)
}
func Fn1391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5655) < 2)
}
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5657) < 2)
}
func Fn1399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5653) < 2)
}
func Fn1403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5426)
}
func Fn1406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5372)
}
func Fn1408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5458)
}
func Fn1410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5476)
}
func Fn1412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5406)
}
func Fn1414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5338)
}
func Fn1418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5448)
}
func Fn1420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5492)
}
func Fn1422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5480)
}
func Fn1425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5490)
}
func Fn1429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5488)
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5472)
}
func Fn1433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5478)
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5486)
}
func Fn1437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5464)
}
func Fn1439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5468)
}
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5378)
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5380)
}
func Fn1445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5452)
}
func Fn1449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5414)
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5358)
}
func Fn1461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5456)
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5394)
}
func Fn1466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5422)
}
func Fn1468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5428)
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5370)
}
func Fn1473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5419) < 2)
}
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5417) < 2)
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5368)
}
func Fn1486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5384)
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5362)
}
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5466)
}
func Fn1495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5344)
}
func Fn1497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5342)
}
func Fn1499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5340)
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5408)
}
func Fn1504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5484)
}
func Fn1507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5454)
}
func Fn1510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5410)
}
func Fn1513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5382)
}
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5482)
}
func Fn1518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5450)
}
func Fn1521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5430)
}
func Fn1524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5470)
}
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5460)
}
func Fn1533(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5494)
}
func Fn1536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5388)
}
func Fn1539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5386)
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5442)
}
func Fn1547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5392)
}
func Fn1550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5390)
}
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5396)
}
func Fn1556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5462)
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5412)
}
func Fn1562(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn1563(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn1567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5446)
}
func Fn1580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5398)
}
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5364)
}
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5444)
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5440)
}
func Fn1594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5438)
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5436)
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn1600(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4535) < 8)
}
func Fn1601(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = b
	*(*int32)(unsafe.Add(a, _consts[55])) = b
	Fn25600(m, 82571412, 2)
	a = m.M
	return
}
func Fn1603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn1620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-785) < 2)
}
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-297) < 2)
}
func Fn1645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2270)
}
func Fn1651(m *base.Module, l0 int32, l1 int64) int64 {
	b := m.M
	var c, e int32
	var d, a int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = base.I64_extend_i32_s(e - c)
	if l1 < d {
		a = l1
	} else {
		a = d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c + base.I32_wrap_i64(a)
	return base.I64_extend32_s(a)
}
func Fn1655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 780)
}
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 304)
}
func Fn1672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-783) < 6130) & base.B2i32(uint32(a+-6891) < 4294961190) & base.B2i32(uint32(a+-6911) < 4294967278)
}
func Fn1681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-783) < 2)
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6911) < 2)
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 190)
}
func Fn1697(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if a == l0 {
		b = 0
	} else {
		b = a
	}
	return b
}
func Fn1737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1517) < 2)
}
func Fn1745(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[56]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = b | 1
	Fn1700(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 798)
}
func Fn1758(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	Fn25600(m, 82577540, 1)
	a = m.M
	return
}
func Fn1759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 194)
}
func Fn1764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2273) < 2)
}
func Fn1771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-782) < 12)
}
func Fn1773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn1774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-294) < 8)
}
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-293) < 5386) & base.B2i32(uint32(a+-1807) < 4294965806) & base.B2i32(uint32(a+-5673) < 4294963432)
}
func Fn1778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-179) < 24)
}
func Fn1783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-777) < 26)
}
func Fn1785(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0&65280)>>(uint(a)%32))) & 65535
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-4 == 2272)
}
func Fn1788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-293) < 24)
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-295) < 2)
}
func Fn1802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-791) < 2)
}
func Fn1807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6911) < 2)
}
func Fn1808(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	Fn25600(m, 82579188, 1)
	a = m.M
	return
}
func Fn1810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2269) < 10)
}
func Fn1819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2276)
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5674)
}
func Fn1825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 192)
}
func Fn1830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 138)
}
func Fn1832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 186)
}
func Fn1834(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0
	return
}
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5673) < 6)
}
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	if 9 < uint32(l0) {
		a = 87
	} else {
		a = 48
	}
	if uint32(l1+-2) < 35 {
		b = (a + l0) & 65535
	} else {
		b = 0
	}
	if -1 < l0 {
		c = b
	} else {
		c = 0
	}
	if l0 < l1 {
		d = c
	} else {
		d = 0
	}
	return d
}
func Fn1843(m *base.Module, l0 float64) int32 {
	return base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000)))
}
func Fn1856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-841) < 6)
}
func Fn1859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2081) < 2)
}
func Fn1860(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	Fn25600(m, 82581340, 2)
	a = m.M
	return
}
func Fn1861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-295) < 5384) & base.B2i32(uint32(a+-842) < 4294966751) & (base.B2i32(uint32(a+-964) < 4294967178) & base.B2i32(uint32(a+-5673) < 4294962593))
}
func Fn1871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 92)
}
func Fn1875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-231) < 2)
}
func Fn1879(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if l0 != 0 {
		a = 1
	} else {
		a = -1
	}
	if l0 == l1 {
		b = 0
	} else {
		b = a
	}
	return b
}
func Fn1882(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if l0 != 0 {
		a = 89435044
	} else {
		a = 89435048
	}
	b = *(*int32)(unsafe.Add(c, uint32(a)))
	return b
}
func Fn1883(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if l0 != 0 {
		a = 612
	} else {
		a = 616
	}
	b = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[61])))
	return b
}
func Fn1884(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if c != 0 {
		a = 612
	} else {
		a = 616
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	return d
}
func Fn1885(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	if b != 0 {
		a = 1231
	} else {
		a = 1237
	}
	return a
}
func Fn1887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2153) < 2)
}
func Fn1890(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	Fn25600(m, 82582772, 3)
	a = m.M
	return
}
func Fn1897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 742)
}
func Fn1898(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	Fn25600(m, 82583292, 2)
	a = m.M
	return
}
func Fn1906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1559) < 2)
}
func Fn1909(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0+-65536) < 1048576)
}
func Fn1910(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&64512 == 55296)
}
func Fn1911(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&64512 == 56320)
}
func Fn1912(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&63488 == 55296)
}
func Fn1913(m *base.Module, l0 int32) int32 {
	var a int32
	if 65535 < l0 {
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn1914(m *base.Module, l0 int32, l1 int32) int32 {
	return l0<<10&1047552 | l1&1023 + 65536
}
func Fn1915(m *base.Module, l0 int32) int32 {
	return int32(uint32(l0+983040)>>10)&1023 | 55296
}
func Fn1926(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0) < 32) | base.B2i32(uint32(l0+-127) < 33)
}
func Fn1962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2499) < 4)
}
func Fn1963(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	Fn25600(m, 82584696, 1)
	a = m.M
	return
}
func Fn1964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-217) < 2)
}
func Fn1972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 800)
}
func Fn1974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-807) < 2)
}
func Fn1988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 750)
}
func Fn1989(m *base.Module, l0 int32) int32 {
	c := m.M
	var a float64
	var b int64
	a = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	if base.F64_ne(a, a) != 0 {
		b = 9221120237041090560
	} else {
		b = base.I64_reinterpret_f64(a)
	}
	return base.I32_wrap_i64(int64(uint64(b)>>32) ^ b)
}
func Fn1990(m *base.Module, l0 float64) int32 {
	var a int64
	if base.F64_ne(l0, l0) != 0 {
		a = 9221120237041090560
	} else {
		a = base.I64_reinterpret_f64(l0)
	}
	return base.I32_wrap_i64(int64(uint64(a)>>32) ^ a)
}
func Fn1991(m *base.Module, l0 float64) int64 {
	var a int64
	if base.F64_ne(l0, l0) != 0 {
		a = 9221120237041090560
	} else {
		a = base.I64_reinterpret_f64(l0)
	}
	return a
}
func Fn1994(m *base.Module) {
	a := m.M
	var b, c int32
	b = Fn25522(m, 83717536)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	return
}
func Fn1995(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = b
	Fn25600(m, 82586124, 1)
	a = m.M
	return
}
func Fn1997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2665) < 2)
}
func Fn1998(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	Fn25600(m, 82586380, 1)
	a = m.M
	return
}
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-317) < 418)
}
func Fn2011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-230) < 12)
}
func Fn2015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-44) < 186)
}
func Fn2026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 744)
}
func Fn2027(m *base.Module, l0 int32) int32 {
	c := m.M
	var a float32
	var b int32
	a = *(*float32)(unsafe.Add(c, uint32(l0)+8))
	if base.F32_ne(a, a) != 0 {
		b = 2143289344
	} else {
		b = base.I32_reinterpret_f32(a)
	}
	return b
}
func Fn2028(m *base.Module, l0 float32) int32 {
	var a int32
	if base.F32_ne(l0, l0) != 0 {
		a = 2143289344
	} else {
		a = base.I32_reinterpret_f32(l0)
	}
	return a
}
func Fn2032(m *base.Module) {
	a := m.M
	var b, c int32
	b = Fn25522(m, 83717608)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	return
}
func Fn2033(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	Fn25600(m, 82587148, 1)
	a = m.M
	return
}
func Fn2038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 110)
}
func Fn2044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-94) < 4)
}
func Fn2063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 738)
}
func Fn2069(m *base.Module, l0 int32) int32 {
	var a int32
	a = 31
	return l0>>(uint(a)%32) | int32(uint32(0-l0)>>(uint(a)%32))
}
func Fn2071(m *base.Module) {
	a := m.M
	var b, c int32
	b = Fn25522(m, 83717680)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	return
}
func Fn2072(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	*(*int32)(unsafe.Add(a, _consts[71])) = b
	Fn25600(m, 82587916, 2)
	a = m.M
	return
}
func Fn2087(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	return base.I32_wrap_i64(int64(uint64(a)>>32) ^ a)
}
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 746)
}
func Fn2093(m *base.Module, l0 int64) int32 {
	var a int64
	a = 63
	return base.I32_wrap_i64(l0>>(uint(a)%64) | int64(uint64(0-l0)>>(uint(a)%64)))
}
func Fn2095(m *base.Module) {
	a := m.M
	var b, c int32
	b = Fn25522(m, 83717752)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	return
}
func Fn2096(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = b
	Fn25600(m, 82588252, 1)
	a = m.M
	return
}
func Fn2097(m *base.Module, l0 float64) float64 {
	return base.F64_div(base.F64_mul(l0, float64(3.141592653589793)), float64(180))
}
func Fn2102(m *base.Module, l0 int64, l1 int32) int64 {
	var a, b int64
	a = base.I64_extend_i32_s(l1)
	b = base.I64_div_s(l0, a)
	return b - base.I64_extend_i32_u(base.B2i32(l0^a < 0)&base.B2i32(b*a != l0))
}
func Fn2103(m *base.Module, l0 int64, l1 int64) int64 {
	var a int64
	a = base.I64_div_s(l0, l1)
	return a - base.I64_extend_i32_u(base.B2i32(l1^l0 < 0)&base.B2i32(a*l1 != l0))
}
func Fn2104(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = base.I32_rem_s(l0, l1)
	if a != 0 {
		b = l1
	} else {
		b = 0
	}
	return (l1^l0)>>31&b + a
}
func Fn2105(m *base.Module, l0 int64, l1 int32) int32 {
	var b, a, c, d int64
	b = 0
	a = base.I64_extend_i32_s(l1)
	c = base.I64_rem_s(l0, a)
	if c != b {
		d = a
	} else {
		d = b
	}
	return base.I32_wrap_i64((l0^a)>>63&d + c)
}
func Fn2106(m *base.Module, l0 int64, l1 int64) int64 {
	var a, b, c int64
	a = 0
	b = base.I64_rem_s(l0, l1)
	if b != a {
		c = l1
	} else {
		c = a
	}
	return (l1^l0)>>63&c + b
}
func Fn2117(m *base.Module, l0 int32) int32 {
	var a int32
	a = l0 >> 31
	return l0 ^ a - a
}
func Fn2118(m *base.Module, l0 int64) int64 {
	var a int64
	a = l0 >> 63
	return l0 ^ a - a
}
func Fn2122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-289) < 2)
}
func Fn2124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 90)
}
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-737) < 22)
}
func Fn2136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1805) < 2)
}
func Fn2138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 236)
}
func Fn2140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-964) < 1315) & base.B2i32(uint32(a+-2269) < 4294965997)
}
func Fn2142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-259) < 2)
}
func Fn2145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-45) < 134)
}
func Fn2147(m *base.Module) {
	a := m.M
	var b, c int32
	b = Fn25522(m, 83717824)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	return
}
func Fn2148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 748)
}
func Fn2149(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	Fn25600(m, 82589684, 1)
	a = m.M
	return
}
func Fn2150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 238)
}
func Fn2155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1283) < 2)
}
func Fn2158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8323) < 2)
}
func Fn2197(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = b
	Fn25600(m, 82590720, 3)
	a = m.M
	return
}
func Fn2198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-953) < 2)
}
func Fn2215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 844)
}
func Fn2244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 842)
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, h, i, j, k, l, n, b, d, o, e, f int32
	g = Fn23114(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(g)+32))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = Fn23100(m, c)
	a = m.M
	if i != 0 {
		b = h
	} else {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[11]))
		l = *(*int32)(unsafe.Add(a, _consts[12]))
		n = base.I32_div_s(l2-l, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(j)
		b = 4
	}
	d = b + 11
	o = base.I32_rem_u_s(d, b)
	e = b * l4
	if e == 0 {
	} else {
		f = d - o
		base.MemoryCopy(m, l2+f+b*l3, l0+f+b*l1, e)
	}
	return
}
func Fn2253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-261) < 2)
}
func Fn2255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2500)
}
func Fn2258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-259) < 2)
}
func Fn2260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-807) < 2)
}
func Fn2268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3763) < 4)
}
func Fn2269(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	Fn25600(m, 82591956, 1)
	a = m.M
	return
}
func Fn2273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-43) < 200)
}
func Fn2277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-98) < 4)
}
func Fn2279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-235) < 6)
}
func Fn2281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6363) < 8)
}
func Fn2285(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1741) < 2)
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn2289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6364) < 6)
}
func Fn2295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-291) < 2)
}
func Fn2339(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a int32
	var d int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		a = 0
	} else {
		d = *(*int64)(unsafe.Add(b, uint32(l0)+24))
		a = base.B2i32(d != -1)
	}
	return a
}
func Fn2381(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[79]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = b | 1
	Fn2302(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 752)
}
func Fn2385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3733) < 2)
}
func Fn2386(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	Fn25600(m, 82594832, 1)
	a = m.M
	return
}
func Fn2390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 756)
}
func Fn2395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3053) < 2)
}
func Fn2398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4065) < 2)
}
func Fn2399(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	Fn25600(m, 82595388, 2)
	a = m.M
	return
}
func Fn2400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4069) < 2)
}
func Fn2402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4067) < 2)
}
func Fn2406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2883) < 2)
}
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2457) < 2)
}
func Fn2411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 340)
}
func Fn2413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 188)
}
func Fn2430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2511) < 2)
}
func Fn2435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2543) < 2)
}
func Fn2437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2865) < 2)
}
func Fn2440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-211) < 2)
}
func Fn2442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2667) < 6)
}
func Fn2447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2545) < 2)
}
func Fn2451(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	*(*int32)(unsafe.Add(a, _consts[84])) = b
	Fn25600(m, 82598932, 2)
	a = m.M
	return
}
func Fn2456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2670)
}
func Fn2459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2668)
}
func Fn2461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-961) < 7) & base.B2i32(uint32(a+-966) < 4294967293)
}
func Fn2464(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
}
func Fn2467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-959) < 12)
}
func Fn2469(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 102)
}
func Fn2471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 108)
}
func Fn2481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-4 == 960)
}
func Fn2484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-961) < 2)
}
func Fn2487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1311) < 2)
}
func Fn2488(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, _consts[86])) = b
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	Fn25600(m, 82600816, 3)
	a = m.M
	return
}
func Fn2496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-964) < 6)
}
func Fn2498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-965) < 4)
}
func Fn2501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 966)
}
func Fn2503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-961) < 2)
}
func Fn2505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-99) < 2)
}
func Fn2507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 106)
}
func Fn2509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 104)
}
func Fn2511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-180) < 6)
}
func Fn2518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-847) < 10)
}
func Fn2522(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[88]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = b | 1
	Fn2517(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2513) < 2)
}
func Fn2524(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = b
	Fn25600(m, 82603732, 1)
	a = m.M
	return
}
func Fn2536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1291) < 12)
}
func Fn2545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1809) < 12)
}
func Fn2547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-233) < 2)
}
func Fn2550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1313) < 2)
}
func Fn2551(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	Fn25600(m, 82605284, 2)
	a = m.M
	return
}
func Fn2553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1289) < 2)
}
func Fn2554(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	Fn25600(m, 82605552, 3)
	a = m.M
	return
}
func Fn2558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-181) < 2)
}
func Fn2562(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[95]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = b | 1
	Fn2521(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-859) < 2)
}
func Fn2566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-183) < 2)
}
func Fn2568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-85) < 2)
}
func Fn2574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 850)
}
func Fn2577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1295) < 2)
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1813) < 2)
}
func Fn2582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1292) < 10)
}
func Fn2584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1773) < 2)
}
func Fn2586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1810) < 10)
}
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3051) < 2)
}
func Fn2592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 852)
}
func Fn2595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1297) < 2)
}
func Fn2598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1815) < 2)
}
func Fn2602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 854)
}
func Fn2607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1299) < 2)
}
func Fn2612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1817) < 2)
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 848)
}
func Fn2618(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	Fn25600(m, 82609708, 1)
	a = m.M
	return
}
func Fn2620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1293) < 2)
}
func Fn2623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1811) < 2)
}
func Fn2625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-961) < 7) & base.B2i32(uint32(a+-966) < 4294967293)
}
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6457) < 4)
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6391) < 2)
}
func Fn2631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7027) < 2)
}
func Fn2633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6269) < 2)
}
func Fn2637(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = b | 1
	Fn2636(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6458)
}
func Fn2639(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	Fn25600(m, 82610880, 1)
	a = m.M
	return
}
func Fn2641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7027) < 2)
}
func Fn2643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-205) < 4)
}
func Fn2645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 206)
}
func Fn2650(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2162) < 4)
}
func Fn2652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6155) < 30)
}
func Fn2658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6174)
}
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6168) < 6)
}
func Fn2665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6176)
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6166)
}
func Fn2680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6171) < 2)
}
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6180)
}
func Fn2693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6182)
}
func Fn2700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6156) < 8)
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	if l1 != 0 {
		a = l1
	} else {
		b = *(*int32)(unsafe.Add(c, uint32(l0)+20))
		a = b
	}
	return a
}
func Fn2706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6157) < 2)
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6161) < 2)
}
func Fn2714(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1 == 1 {
		a = 7
	} else {
		a = l1 + -1
	}
	return a
}
func Fn2715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6159) < 2)
}
func Fn2719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6169) < 2)
}
func Fn2726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6164)
}
func Fn2732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6178)
}
func Fn2735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5085) < 2)
}
func Fn2759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2159) < 2)
}
func Fn2760(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = b
	*(*int32)(unsafe.Add(a, _consts[100])) = b
	Fn25600(m, 82616596, 2)
	a = m.M
	return
}
func Fn2761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3773) < 2)
}
func Fn2762(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = b
	Fn25600(m, 82616604, 1)
	a = m.M
	return
}
func Fn2764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4107) < 2)
}
func Fn2765(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = b
	Fn25600(m, 82616860, 2)
	a = m.M
	return
}
func Fn2767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[104]))
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		return base.B2i32(uint32(d+-4699) < 2)
	}
	return 0
}
func Fn2768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4699) < 2)
}
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2267) < 2436) & base.B2i32(uint32(a+-4105) < 4294965460) & base.B2i32(uint32(a+-4697) < 4294966706)
}
func Fn2774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[104]))
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		return base.B2i32(uint32(d+-4105) < 2)
	}
	return 0
}
func Fn2775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4105) < 2)
}
func Fn2779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[104]))
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		return base.B2i32(uint32(d+-4697) < 2)
	}
	return 0
}
func Fn2780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4697) < 2)
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, _consts[104]))
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(b+c<<3)+16))
		return base.B2i32(uint32(d+-4701) < 2)
	}
	return 0
}
func Fn2785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4701) < 2)
}
func Fn2788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn2791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2267) < 2)
}
func Fn2795(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = 0
	if c < l1 {
		a = l1
	} else {
		a = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if a <= d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = a
	}
	return
}
func Fn2796(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = 0
	if c < l1 {
		a = l1
	} else {
		a = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d <= a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = a
	}
	return
}
func Fn2797(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = 0
	if c < l1 {
		a = l1
	} else {
		a = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if a <= d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = a
	}
	return
}
func Fn2798(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = 0
	if c < l1 {
		a = l1
	} else {
		a = c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if d <= a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = a
	}
	return
}
func Fn2802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3087) < 2)
}
func Fn2806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2155) < 2)
}
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2213) < 2)
}
func Fn2812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2157) < 10)
}
func Fn2816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2158) < 4)
}
func Fn2824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2163) < 2)
}
func Fn2826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6153) < 2)
}
func Fn2828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7513) < 4)
}
func Fn2831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 7514)
}
func Fn2834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-128) < 6)
}
func Fn2840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 460)
}
func Fn2842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4533) < 2)
}
func Fn2855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3991) < 2)
}
func Fn2856(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = b
	Fn25600(m, 82622180, 2)
	a = m.M
	return
}
func Fn2863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3789) < 2)
}
func Fn2864(m *base.Module, l0 int32) int32 {
	b := m.M
	var c int32
	var a int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	a = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	return c*51 + base.I32_wrap_i64(int64(uint64(a)>>32)^a)
}
func Fn2865(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[107]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = b | 1
	Fn2858(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3837) < 2)
}
func Fn2880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3960)
}
func Fn2881(m *base.Module, l0 int32, l1 int64) int32 {
	var c, a, d int64
	var b int32
	if l1&3 != 0 {
		b = 0
	} else {
		c = base.I64_rem_s(l1, int64(100))
		a = 0
		d = base.I64_rem_s(l1, int64(400))
		b = base.B2i32(c != a) | base.B2i32(d == a)
	}
	return b
}
func Fn2885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 426)
}
func Fn2910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 436)
}
func Fn2928(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	return c<<6 + b<<11 + d ^ b&-2048
}
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3959) < 4)
}
func Fn2933(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[108]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = b | 1
	Fn2870(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2934(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	Fn25600(m, 82623740, 2)
	a = m.M
	return
}
func Fn2937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4509) < 2)
}
func Fn2938(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	Fn25600(m, 82623748, 2)
	a = m.M
	return
}
func Fn2958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3963) < 2)
}
func Fn2959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3852)
}
func Fn2972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3800)
}
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3851) < 4)
}
func Fn2990(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[113]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = b | 1
	Fn2921(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2991(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	Fn25600(m, 82625044, 2)
	a = m.M
	return
}
func Fn2992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7633) < 2)
}
func Fn2993(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	Fn25600(m, 82625052, 1)
	a = m.M
	return
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d int32
	b = l1
	c = l2
	d = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	return
}
func Fn2996(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+9)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	return b*60 + c*3600 + d
}
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3989) < 2)
}
func Fn3005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4511) < 2)
}
func Fn3006(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	Fn25600(m, 82625592, 2)
	a = m.M
	return
}
func Fn3009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 450)
}
func Fn3011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4027) < 2)
}
func Fn3013(m *base.Module, l0 int64) int32 {
	var c, a, d int64
	var b int32
	if l0&3 != 0 {
		b = 0
	} else {
		c = base.I64_rem_s(l0, int64(100))
		a = 0
		d = base.I64_rem_s(l0, int64(400))
		b = base.B2i32(c != a) | base.B2i32(d == a)
	}
	return b
}
func Fn3014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4973) < 2)
}
func Fn3018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7165) < 2)
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3791) < 6)
}
func Fn3031(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[119]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = b | 1
	Fn3021(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3032(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	*(*int32)(unsafe.Add(a, _consts[121])) = b
	Fn25600(m, 82627772, 2)
	a = m.M
	return
}
func Fn3033(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3987) < 2)
}
func Fn3035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3792)
}
func Fn3046(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[122]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = b | 1
	Fn3022(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3794)
}
func Fn3064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4087) < 2)
}
func Fn3065(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	Fn25600(m, 82628596, 1)
	a = m.M
	return
}
func Fn3067(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = b
	Fn25600(m, 82628852, 1)
	a = m.M
	return
}
func Fn3069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4025) < 2)
}
func Fn3074(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	Fn25600(m, 82629364, 1)
	a = m.M
	return
}
func Fn3076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4019) < 2)
}
func Fn3079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4021) < 2)
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3799) < 4)
}
func Fn3083(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	Fn25600(m, 82629876, 1)
	a = m.M
	return
}
func Fn3084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4299) < 2)
}
func Fn3085(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	Fn25600(m, 82629880, 1)
	a = m.M
	return
}
func Fn3087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3891) < 2)
}
func Fn3090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3893) < 2)
}
func Fn3094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3839) < 4)
}
func Fn3098(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = b
	*(*int32)(unsafe.Add(a, _consts[129])) = b
	Fn25600(m, 82630140, 2)
	a = m.M
	return
}
func Fn3099(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[130]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = b | 1
	Fn2873(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3840)
}
func Fn3101(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = b
	Fn25600(m, 82630148, 1)
	a = m.M
	return
}
func Fn3104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3881) < 2)
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3889) < 2)
}
func Fn3106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 430)
}
func Fn3132(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[132]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = b | 1
	Fn3103(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3797) < 2)
}
func Fn3136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3855) < 4)
}
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 434)
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-426) < 4107) & base.B2i32(uint32(a+-438) < 4294967286) & base.B2i32(uint32(a+-4531) < 4294963213)
}
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3825) < 2)
}
func Fn3152(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	Fn25600(m, 82636716, 3)
	a = m.M
	return
}
func Fn3155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3874)
}
func Fn3158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4247) < 2)
}
func Fn3159(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	Fn25600(m, 82637244, 1)
	a = m.M
	return
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3883) < 2)
}
func Fn3163(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3885) < 2)
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3859) < 2)
}
func Fn3178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3863) < 2)
}
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3869) < 2)
}
func Fn3186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3975) < 2)
}
func Fn3194(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = b
	Fn25600(m, 82637336, 1)
	a = m.M
	return
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3861) < 2)
}
func Fn3197(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	*(*int32)(unsafe.Add(a, _consts[139])) = b
	Fn25600(m, 82637344, 2)
	a = m.M
	return
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3967) < 2)
}
func Fn3207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3856)
}
func Fn3208(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = b
	Fn25600(m, 82637360, 1)
	a = m.M
	return
}
func Fn3212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 432)
}
func Fn3216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3867) < 2)
}
func Fn3220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3879) < 2)
}
func Fn3224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3887) < 2)
}
func Fn3229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3865) < 2)
}
func Fn3234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3971) < 2)
}
func Fn3235(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	Fn25600(m, 82637960, 1)
	a = m.M
	return
}
func Fn3236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3997) < 2)
}
func Fn3240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3977) < 2)
}
func Fn3245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4013) < 2)
}
func Fn3247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3873) < 6)
}
func Fn3248(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	Fn25600(m, 82638496, 1)
	a = m.M
	return
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3995) < 2)
}
func Fn3250(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	Fn25600(m, 82638756, 1)
	a = m.M
	return
}
func Fn3252(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	return b + c + d + e
}
func Fn3253(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = b
	*(*int32)(unsafe.Add(a, _consts[145])) = b
	Fn25600(m, 82638760, 2)
	a = m.M
	return
}
func Fn3257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 428)
}
func Fn3262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3871) < 2)
}
func Fn3264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3876)
}
func Fn3265(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	Fn25600(m, 82639368, 1)
	a = m.M
	return
}
func Fn3267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3993) < 2)
}
func Fn3279(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[147]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = b | 1
	Fn2850(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3283(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[148]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = b | 1
	Fn2849(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3287(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[149]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = b | 1
	Fn3119(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3843) < 2)
}
func Fn3296(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[150]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = b | 1
	Fn3285(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-438) < 10)
}
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-439) < 2)
}
func Fn3311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-441) < 2)
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-443) < 2)
}
func Fn3325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-445) < 2)
}
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 448)
}
func Fn3329(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = b
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	Fn25600(m, 82641532, 3)
	a = m.M
	return
}
func Fn3336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7983) < 2)
}
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7991) < 2)
}
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3991) < 2)
}
func Fn3345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3973) < 2)
}
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3999) < 2)
}
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4001) < 2)
}
func Fn3353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4003) < 2)
}
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4005) < 2)
}
func Fn3358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4007) < 2)
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4009) < 2)
}
func Fn3364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4011) < 2)
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-436) < 14) & base.B2i32(uint32(a+-448) < 4294967286)
}
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-129) < 2)
}
func Fn3375(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var c, d int64
	var a int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if l1 < c {
		a = 0
	} else {
		d = *(*int64)(unsafe.Add(b, uint32(l0)+32))
		a = base.B2i32(l1 <= d)
	}
	return a
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3965) < 2)
}
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4249) < 2)
}
func Fn3394(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[154]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = b | 1
	Fn3382(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3395(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = b
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	*(*int32)(unsafe.Add(a, _consts[157])) = b
	Fn25600(m, 82645868, 3)
	a = m.M
	return
}
func Fn3406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4531) < 2)
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 7606)
}
func Fn3418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7785) < 2)
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4084)
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4082)
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7787) < 2)
}
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 724)
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4081) < 6)
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-131) < 2)
}
func Fn3463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7605) < 4)
}
func Fn3473(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = b
	*(*int32)(unsafe.Add(a, _consts[159])) = b
	Fn25600(m, 82648836, 2)
	a = m.M
	return
}
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-861) < 86)
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-862) < 26)
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1777) < 2)
}
func Fn3515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-877) < 4)
}
func Fn3523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3055) < 2)
}
func Fn3525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 878)
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4095) < 2)
}
func Fn3546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-809) < 32)
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-911) < 2)
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4669) < 2)
}
func Fn3561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return c
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4347) < 4)
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3969) < 2)
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-942) < 4)
}
func Fn3586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-871) < 4)
}
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-888) < 36)
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 924)
}
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7961) < 2)
}
func Fn3635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-863) < 2)
}
func Fn3650(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-263) < 2)
}
func Fn3655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-875) < 2)
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5603) < 2)
}
func Fn3659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5621) < 2)
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1211) < 2)
}
func Fn3694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	return
}
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4351) < 4)
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-861) < 86)
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1125) < 2)
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 890)
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-823) < 2)
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 866)
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1305) < 2)
}
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1307) < 2)
}
func Fn3751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 836)
}
func Fn3755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-881) < 2)
}
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1309) < 2)
}
func Fn3767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2863) < 2)
}
func Fn3768(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = b
	Fn25600(m, 82659332, 1)
	a = m.M
	return
}
func Fn3770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7591) < 2)
}
func Fn3773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4615) < 2)
}
func Fn3776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3979) < 2)
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4675) < 2)
}
func Fn3782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7425) < 2)
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7619) < 2)
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4089) < 2)
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 112)
}
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2455) < 2)
}
func Fn3795(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = b
	Fn25600(m, 82660132, 1)
	a = m.M
	return
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4723) < 2)
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-872) < 54) & base.B2i32(uint32(a+-924) < 4294967246)
}
func Fn3803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3895) < 6)
}
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 74)
}
func Fn3808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 152)
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 834)
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-915) < 2)
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5663) < 2)
}
func Fn3839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7025) < 2)
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 940)
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6525) < 2)
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-899) < 4)
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4015) < 280) & base.B2i32(uint32(a+-4293) < 4294967020)
}
func Fn3861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4239) < 308) & base.B2i32(uint32(a+-4543) < 4294966996)
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 80)
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1807) < 2)
}
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1823) < 2)
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-95) < 2)
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 900)
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4099) < 2)
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.M
	var b, f, c, d, g, e, h, a int32
	b = *(*int32)(unsafe.Add(i, uint32(l0)+64))
	f = base.B2i32(l1 <= b)
	c = l1 & 3
	d = f & base.B2i32(c == 0)
	if l1 <= b {
		a = d
	} else {
		if c != 0 {
			a = d
		} else {
			g = base.I32_rem_s(l1, int32(100))
			e = 0
			h = base.I32_rem_s(l1, int32(400))
			a = base.B2i32(g != e) | base.B2i32(h == e)
		}
	}
	return a
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4352)
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-810) < 12)
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-909) < 2)
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 934)
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4041) < 8)
}
func Fn3947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4042)
}
func Fn3949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1498) < 4)
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-905) < 2)
}
func Fn3957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4046)
}
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4044)
}
func Fn3963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-895) < 4)
}
func Fn3979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-4 == 3896)
}
func Fn3980(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[162])) = b
	*(*int32)(unsafe.Add(a, _consts[163])) = b
	Fn25600(m, 82667436, 2)
	a = m.M
	return
}
func Fn3981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4015) < 2)
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4017) < 2)
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1504)
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1745) < 4)
}
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1746)
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 828)
}
func Fn4019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-921) < 2)
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 932)
}
func Fn4029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4057) < 6)
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1502)
}
func Fn4035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4060)
}
func Fn4038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4058)
}
func Fn4040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 76)
}
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 78)
}
func Fn4048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 66)
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 70)
}
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 68)
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1499) < 2)
}
func Fn4074(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -4
	return base.B2i32(uint32(a+-896) < 25) & base.B2i32(uint32(a+-903) < 4294967291) & base.B2i32(uint32(a+-907) < 4294967294) & (base.B2i32(uint32(a+-913) < uint32(b)) & base.B2i32(uint32(a+-919) < uint32(b)))
}
func Fn4081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-811) < 10)
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-903) < 2)
}
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3043) < 8)
}
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3044)
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3048)
}
func Fn4104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3046)
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-913) < 2)
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 936)
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 896)
}
func Fn4120(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	return
}
func Fn4127(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)+8))
		return c
	}
	return 0
}
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 872)
}
func Fn4131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5765) < 2)
}
func Fn4142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6539) < 2)
}
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-862) < 26)
}
func Fn4146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1307) < 5234) & base.B2i32(uint32(a+-3055) < 4294965550) & (base.B2i32(uint32(a+-4095) < 4294966258) & base.B2i32(uint32(a+-6539) < 4294964854))
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1821) < 2)
}
func Fn4157(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[164]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = b | 1
	Fn4149(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn4164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-809) < 3091) & base.B2i32(uint32(a+-3896) < 4294964241)
}
func Fn4167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return c
}
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1497) < 10)
}
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 72)
}
func Fn4173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 122)
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 830)
}
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-907) < 2)
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 124)
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-951) < 2)
}
func Fn4190(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if a != 0 {
		b = a
	} else {
		b = l1
	}
	return b
}
func Fn4191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2245) < 2)
}
func Fn4192(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = b
	Fn25600(m, 82677752, 1)
	a = m.M
	return
}
func Fn4195(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-943) < 2)
}
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3897) < 2)
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-872) < 74) & base.B2i32(uint32(a+-924) < 4294967246) & base.B2i32(uint32(a+-942) < 4294967280)
}
func Fn4203(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l1&281474976710655 ^ 25214903917
	return
}
func Fn4204(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a int64
	c = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	a = c*25214903917 + 11
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a & 281474976710655
	return base.I32_wrap_i64(int64(uint64(a) >> 16))
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1749) < 2)
}
func Fn4208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a != 877) & base.B2i32(uint32(a+-883) < 4294967293) & (base.B2i32(uint32(a+-863) < 24) & base.B2i32(uint32(a+-875) < 4294967292))
}
func Fn4211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-811) < 21) & base.B2i32(uint32(a+-830) < 4294967287)
}
func Fn4214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-888) < 43) & base.B2i32(uint32(a+-927) < 4294967293)
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-917) < 2)
}
func Fn4219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 830)
}
func Fn4221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-907) < 2)
}
func Fn4223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5753) < 2)
}
func Fn4233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 884)
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4293) < 2)
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-865) < 6)
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-822) < 4)
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-889) < 6)
}
func Fn4258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8289) < 2)
}
func Fn4263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 868)
}
func Fn4268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 892)
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1841) < 2)
}
func Fn4279(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[166]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = b | 1
	Fn3995(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn4280(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = b
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	Fn25600(m, 82681876, 2)
	a = m.M
	return
}
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if l1 != 0 {
		a = 20
	} else {
		a = 16
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0+a)))
	return b
}
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if l1 != 0 {
		a = 16
	} else {
		a = 20
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0+a)))
	return b
}
func Fn4309(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if a != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(a)+28))
		return c
	}
	return 0
}
func Fn4310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 830)
}
func Fn4313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4901) < 2)
}
func Fn4320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7161) < 2)
}
func Fn4324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-919) < 2)
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 938)
}
func Fn4334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5665) < 2)
}
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4348)
}
func Fn4349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-907) < 2)
}
func Fn4350(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	Fn25600(m, 82683980, 1)
	a = m.M
	return
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 64)
}
func Fn4354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4357(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-926) < 6)
}
func Fn4360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 928)
}
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6939) < 2)
}
func Fn4368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4079) < 2)
}
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 832)
}
func Fn4377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-927) < 4)
}
func Fn4383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-883) < 4)
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6365) < 2)
}
func Fn4389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 838)
}
func Fn4404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 826)
}
func Fn4406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1510)
}
func Fn4413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 826)
}
func Fn4415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1509) < 4)
}
func Fn4418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	return
}
func Fn4419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = d + l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	return b
}
func Fn4420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 740)
}
func Fn4422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 754)
}
func Fn4424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	return
}
func Fn4425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1725) < 2)
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2887) < 840) & base.B2i32(uint32(a+-3725) < 4294966460)
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2889) < 4796) & base.B2i32(uint32(a+-3727) < 4294966460) & (base.B2i32(uint32(a+-6881) < 4294964144) & base.B2i32(uint32(a+-7683) < 4294966502))
}
func Fn4431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2889) < 4796) & base.B2i32(uint32(a+-3727) < 4294966460) & base.B2i32(uint32(a+-7683) < 4294963342)
}
func Fn4433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2251) < 5276) & base.B2i32(uint32(a+-6697) < 4294962852) & (base.B2i32(uint32(a+-7053) < 4294966942) & base.B2i32(uint32(a+-7525) < 4294966826))
}
func Fn4435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7723) < 4)
}
func Fn4437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3761) < 4066) & base.B2i32(uint32(a+-7405) < 4294963654) & (base.B2i32(uint32(a+-7621) < 4294967084) & base.B2i32(uint32(a+-7823) < 4294967096))
}
func Fn4441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5973) < 732) & base.B2i32(uint32(a+-6703) < 4294966568)
}
func Fn4443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6825) < 906) & base.B2i32(uint32(a+-7339) < 4294966784) & (base.B2i32(uint32(a+-7609) < 4294967028) & base.B2i32(uint32(a+-7729) < 4294967178))
}
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6701) < 6) & base.B2i32(uint32(a+-6705) < 4294967294)
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7279) < 322) & base.B2i32(uint32(a+-7583) < 4294966996) & base.B2i32(uint32(a+-7593) < 4294967288)
}
func Fn4453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4567) < 2718) & base.B2i32(uint32(a+-6699) < 4294965166) & (base.B2i32(uint32(a+-7277) < 4294966720) & base.B2i32(uint32(a+-7283) < 4294967292))
}
func Fn4455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3891) < 3712) & base.B2i32(uint32(a+-4019) < 4294967172) & (base.B2i32(uint32(a+-4025) < 4294967294) & base.B2i32(uint32(a+-7601) < 4294963722))
}
func Fn4458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7691) < 16) & base.B2i32(uint32(a+-7695) < 4294967294) & base.B2i32(uint32(a+-7705) < 4294967288)
}
func Fn4461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7705) < 2)
}
func Fn4464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1749) < 2)
}
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	if l1 == b {
	} else {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(base.B2i32(b == c))
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(base.B2i32(d == c))
	}
	if l1 == 0 {
	} else {
		e = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	}
	return l0
}
func Fn4481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1317) < 76)
}
func Fn4483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1128) < 80)
}
func Fn4484(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	Fn25600(m, 82690708, 1)
	a = m.M
	return
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1330)
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1333) < 6)
}
func Fn4495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1332) < 8)
}
func Fn4498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1342)
}
func Fn4501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1388)
}
func Fn4504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1390)
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1344)
}
func Fn4511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1322) < 4)
}
func Fn4514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1334) < 4)
}
func Fn4517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1356)
}
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1179) < 2)
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1358)
}
func Fn4526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1181) < 2)
}
func Fn4529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1362)
}
func Fn4532(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1185) < 2)
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1360)
}
func Fn4538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1183) < 2)
}
func Fn4541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1364)
}
func Fn4544(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1187) < 2)
}
func Fn4547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1366)
}
func Fn4550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1189) < 2)
}
func Fn4553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1368)
}
func Fn4556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1191) < 2)
}
func Fn4559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1370)
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1193) < 2)
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1348)
}
func Fn4568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1171) < 2)
}
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1354)
}
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1177) < 2)
}
func Fn4577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1372)
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1195) < 2)
}
func Fn4583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1374)
}
func Fn4586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1197) < 2)
}
func Fn4589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1376)
}
func Fn4592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1199) < 2)
}
func Fn4595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1378)
}
func Fn4598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1201) < 2)
}
func Fn4601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1350)
}
func Fn4604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1173) < 2)
}
func Fn4607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1352)
}
func Fn4610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1175) < 2)
}
func Fn4613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1326)
}
func Fn4616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1323) < 2)
}
func Fn4620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1319) < 2)
}
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1381) < 2)
}
func Fn4627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1335) < 2)
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1340)
}
func Fn4633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1384)
}
func Fn4635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1318) < 4)
}
func Fn4638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1386)
}
func Fn4641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1328)
}
func Fn4643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-4 == 1380)
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1346)
}
func Fn4649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1315) < 2)
}
func Fn4650(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	Fn25600(m, 82704540, 3)
	a = m.M
	return
}
func Fn4652(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1135) < 2)
}
func Fn4655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1133) < 2)
}
func Fn4658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1719) < 6)
}
func Fn4659(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	Fn25600(m, 82705332, 2)
	a = m.M
	return
}
func Fn4662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1720)
}
func Fn4664(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l1 + -10 {
	case 0, 3:
		a = 1
	default:
		a = base.B2i32(l1 == 133) | base.B2i32(l1&-2 == 8232)
	}
	return a
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a int32
	b = 1
	if l1 == 10 {
		a = b
	} else {
		if l1 == 133 {
			a = b
		} else {
			if l1&-2 == 8232 {
				a = b
			} else {
				a = base.B2i32(l1 == 13) & base.B2i32(l2 != 10)
			}
		}
	}
	return a
}
func Fn4666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1722)
}
func Fn4676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-971) < 154)
}
func Fn4686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-977) < 2)
}
func Fn4690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1064) < 6)
}
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1086) < 6)
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-981) < 2)
}
func Fn4703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-990) < 10)
}
func Fn4716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1010)
}
func Fn4718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 986)
}
func Fn4728(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-979) < 2)
}
func Fn4732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1009) < 6)
}
func Fn4737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1041) < 2)
}
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1006)
}
func Fn4744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1035) < 2)
}
func Fn4749(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+33)))
	if c != 0 {
		a = 0
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
		a = d
	}
	return a
}
func Fn4756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1131) < 2)
}
func Fn4759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1137) < 2)
}
func Fn4762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1157) < 2)
}
func Fn4765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1155) < 2)
}
func Fn4768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1161) < 2)
}
func Fn4771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1159) < 2)
}
func Fn4774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1165) < 2)
}
func Fn4777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1163) < 2)
}
func Fn4780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1169) < 2)
}
func Fn4783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1167) < 2)
}
func Fn4786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1141) < 2)
}
func Fn4789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1139) < 2)
}
func Fn4792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1145) < 2)
}
func Fn4795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1143) < 2)
}
func Fn4798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1149) < 2)
}
func Fn4801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1147) < 2)
}
func Fn4804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1153) < 2)
}
func Fn4807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1151) < 2)
}
func Fn4812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1129) < 2)
}
func Fn4821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1021) < 2)
}
func Fn4822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1019) < 2)
}
func Fn4823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1023) < 4)
}
func Fn4824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1053) < 2)
}
func Fn4836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1074) < 6)
}
func Fn4844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1092) < 6)
}
func Fn4852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1029) < 2)
}
func Fn4857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1003) < 6)
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1105) < 2)
}
func Fn4877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1043) < 2)
}
func Fn4883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1103) < 2)
}
func Fn4890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1031) < 2)
}
func Fn4895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1114)
}
func Fn4902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1108)
}
func Fn4909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1033) < 2)
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-972) < 12)
}
func Fn4919(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	Fn25600(m, 82719096, 1)
	a = m.M
	return
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1056)
}
func Fn4927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-973) < 2)
}
func Fn4931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1063) < 20)
}
func Fn4934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn4939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1001) < 2)
}
func Fn4948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1049) < 2)
}
func Fn4949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1051) < 2)
}
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3673) < 2)
}
func Fn4953(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3031) < 2)
}
func Fn4964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-984) < 32)
}
func Fn4968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1083) < 20)
}
func Fn4970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1016) < 40)
}
func Fn4987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2551) < 2)
}
func Fn4988(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	Fn25600(m, 82721428, 2)
	a = m.M
	return
}
func Fn4991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1027) < 2)
}
func Fn4999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-947) < 12) & base.B2i32(uint32(a+-957) < 4294967288)
}
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-957) < 2)
}
func Fn5026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-947) < 2)
}
func Fn5029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2885) < 2)
}
func Fn5034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1122)
}
func Fn5039(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1116)
}
func Fn5044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-993) < 2)
}
func Fn5049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-997) < 2)
}
func Fn5054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-975) < 2)
}
func Fn5059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-989) < 12)
}
func Fn5095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1062) < 46)
}
func Fn5096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1208)
}
func Fn5099(m *base.Module, l0 int32) int32 {
	var a int32
	if 25 < uint32(l0+-97) {
		if uint32(l0+-65) < 26 {
			a = l0 | 32
		} else {
			a = l0
		}
		return a
	}
	return (l0 + 96) & 95
}
func Fn5100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-803) < 2)
}
func Fn5143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-955) < 2)
}
func Fn5146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-83) < 2)
}
func Fn5149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1065) < 2)
}
func Fn5153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1075) < 2)
}
func Fn5156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1072)
}
func Fn5161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-991) < 2)
}
func Fn5166(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-995) < 2)
}
func Fn5169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1089) < 2)
}
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1095) < 2)
}
func Fn5175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1070)
}
func Fn5178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1100)
}
func Fn5183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1112)
}
func Fn5186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-985) < 4)
}
func Fn5193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1067) < 2)
}
func Fn5196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1077) < 2)
}
func Fn5199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1087) < 2)
}
func Fn5202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1093) < 2)
}
func Fn5205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1080)
}
func Fn5208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1098)
}
func Fn5213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1058)
}
func Fn5222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1017) < 2)
}
func Fn5224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1303) < 2)
}
func Fn5233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1127) < 84)
}
func Fn5240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2869) < 2)
}
func Fn5241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2891) < 2)
}
func Fn5243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1060)
}
func Fn5261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1012)
}
func Fn5265(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1039) < 2)
}
func Fn5267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1004)
}
func Fn5271(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1037) < 2)
}
func Fn5275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1045) < 2)
}
func Fn5279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1047) < 2)
}
func Fn5283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1024)
}
func Fn5288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1118)
}
func Fn5293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1120)
}
func Fn5297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1203) < 4)
}
func Fn5300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1204)
}
func Fn5304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1084)
}
func Fn5310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1110)
}
func Fn5312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3097) < 4592) & base.B2i32(uint32(a+-6783) < 4294963626) & base.B2i32(uint32(a+-7685) < 4294966402)
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3029) < 2)
}
func Fn5318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 360)
}
func Fn5321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2897) < 2)
}
func Fn5323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3029) < 2)
}
func Fn5327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2673) < 2)
}
func Fn5330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3725) < 2)
}
func Fn5332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3727) < 2)
}
func Fn5335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3729) < 2)
}
func Fn5338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3731) < 2)
}
func Fn5341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2887) < 2)
}
func Fn5343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2889) < 2)
}
func Fn5346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2867) < 2)
}
func Fn5348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7685) < 4)
}
func Fn5351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6783) < 8)
}
func Fn5353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3097) < 16)
}
func Fn5356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7685) < 4)
}
func Fn5359(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7723) < 2)
}
func Fn5362(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7725) < 2)
}
func Fn5365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7781) < 2)
}
func Fn5369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3100)
}
func Fn5373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3098)
}
func Fn5375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3103) < 2)
}
func Fn5378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5749) < 2)
}
func Fn5382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 7686)
}
func Fn5385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7827) < 2)
}
func Fn5387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6788)
}
func Fn5390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7637) < 2)
}
func Fn5393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7783) < 2)
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3097) < 16)
}
func Fn5401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6657) < 2)
}
func Fn5403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4063) < 2)
}
func Fn5405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7683) < 2)
}
func Fn5408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6659) < 2)
}
func Fn5411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3108)
}
func Fn5413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5973) < 2)
}
func Fn5415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5753) < 2)
}
func Fn5418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3106)
}
func Fn5420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7053) < 2)
}
func Fn5422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3102) < 4)
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6784)
}
func Fn5426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6825) < 2)
}
func Fn5428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6786)
}
func Fn5430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7729) < 2)
}
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3110)
}
func Fn5435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7609) < 2)
}
func Fn5438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6783) < 8)
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7339) < 2)
}
func Fn5446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6293) < 2)
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6293) < 2)
}
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-219) < 2)
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6843) < 2)
}
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-299) < 2)
}
func Fn5471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6291) < 2)
}
func Fn5473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-787) < 4)
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-788) < 5503) & base.B2i32(uint32(a+-6289) < 4294961797)
}
func Fn5480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6289) < 2)
}
func Fn5482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 200)
}
func Fn5494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 788)
}
func Fn5508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4977) < 342) & base.B2i32(uint32(a+-5317) < 4294966958)
}
func Fn5509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4977) < 2)
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6277) < 2)
}
func Fn5565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 502)
}
func Fn5581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1438) < 16)
}
func Fn5595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	return
}
func Fn5596(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	Fn25600(m, 82750092, 1)
	a = m.M
	return
}
func Fn5602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3771) < 2)
}
func Fn5604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn5607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5693) < 2)
}
func Fn5611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	return l0
}
func Fn5612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return l0
}
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4903) < 2)
}
func Fn5621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1429) < 50)
}
func Fn5623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7253) < 2)
}
func Fn5625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7287) < 2)
}
func Fn5628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1490) < 6)
}
func Fn5641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1856)
}
func Fn5643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7287) < 2)
}
func Fn5646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 322)
}
func Fn5648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1531) < 2)
}
func Fn5653(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	Fn25600(m, 82752996, 3)
	a = m.M
	return
}
func Fn5656(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[185]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = b | 1
	Fn5547(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn5657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 318)
}
func Fn5660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 812)
}
func Fn5663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 814)
}
func Fn5670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-735) < 2)
}
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5909) < 2)
}
func Fn5676(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	Fn25600(m, 82755376, 1)
	a = m.M
	return
}
func Fn5677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6535) < 2)
}
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6537) < 2)
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7061) < 2)
}
func Fn5688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2547) < 2)
}
func Fn5690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn5692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1727) < 2)
}
func Fn5695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1487) < 2)
}
func Fn5696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1408) < 82)
}
func Fn5698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1429) < 50)
}
func Fn5705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1479) < 4)
}
func Fn5707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4295) < 2)
}
func Fn5712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-281) < 2)
}
func Fn5713(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	Fn25600(m, 82757284, 1)
	a = m.M
	return
}
func Fn5714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4703) < 16)
}
func Fn5717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4708)
}
func Fn5719(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	e := m.M
	var a, d, b, c float64
	a = float64(1)
	d = *(*float64)(unsafe.Add(e, uint32(l0)+8))
	b = base.F64_div(d, l2)
	if base.F64_gt(b, a) != 0 {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn5720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4714)
}
func Fn5722(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	e := m.M
	var a, d, b, c float64
	a = float64(1)
	d = *(*float64)(unsafe.Add(e, uint32(l0)+8))
	b = base.F64_div(d, l1)
	if base.F64_gt(b, a) != 0 {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn5723(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4712)
}
func Fn5725(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	g := m.M
	var h, a, i, b, d, e, c, f float64
	h = *(*float64)(unsafe.Add(g, uint32(l0)+8))
	a = base.F64_div(h, l1)
	i = *(*float64)(unsafe.Add(g, uint32(l0)+16))
	b = base.F64_div(i, l2)
	if base.F64_ne(a, a) != 0 {
		e = a
		goto b
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	c = b
c:
	if base.F64_gt(c, float64(1)) != 0 {
		goto d
	}
	f = c
e:
	return f
b:
	c = e
	goto c
a:
	if base.F64_le(a, b) != 0 {
		goto f
	}
	d = b
g:
	e = d
	goto b
f:
	d = a
	goto g
d:
	f = float64(1)
	goto e
}
func Fn5726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4716)
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4703) < 16)
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4704)
}
func Fn5736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4710)
}
func Fn5738(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	f := m.M
	var g, a, h, b, c, d, e float64
	g = *(*float64)(unsafe.Add(f, uint32(l0)+8))
	a = base.F64_div(g, l1)
	h = *(*float64)(unsafe.Add(f, uint32(l0)+16))
	b = base.F64_div(h, l2)
	if base.F64_ne(a, a) != 0 {
		d = a
		goto b
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_div(float64(1), b), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	e = b
c:
	return e
b:
	e = d
	goto c
a:
	if base.F64_le(a, b) != 0 {
		goto d
	}
	c = b
e:
	d = c
	goto b
d:
	c = a
	goto e
}
func Fn5739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4706)
}
func Fn5761(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[189]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = b | 1
	Fn5513(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn5762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1533) < 2)
}
func Fn5764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	return
}
func Fn5780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3063) < 2)
}
func Fn5781(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[190])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	*(*uint8)(unsafe.Add(a, _consts[192])) = uint8(b)
	Fn25600(m, 82759976, 1)
	a = m.M
	return
}
func Fn5784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1415) < 12)
}
func Fn5786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1429) < 50)
}
func Fn5791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6137) < 2)
}
func Fn5801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
}
func Fn5803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	return
}
func Fn5806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l1
	return
}
func Fn5829(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[193])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[194])) = b
	Fn25600(m, 82760760, 1)
	a = m.M
	return
}
func Fn5830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1438) < 16)
}
func Fn5832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6271) < 76) & base.B2i32(uint32(a+-6279) < 4294967294) & base.B2i32(uint32(a+-6343) < 4294967240)
}
func Fn5839(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6139) < 2)
}
func Fn5843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6279) < 2)
}
func Fn5847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6285) < 2)
}
func Fn5851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6281) < 2)
}
func Fn5854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6275) < 2)
}
func Fn5858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6273) < 2)
}
func Fn5862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6271) < 2)
}
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6343) < 2)
}
func Fn5868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6345) < 2)
}
func Fn5872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6283) < 2)
}
func Fn5875(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[195]))
	return base.B2i32(l0 == a)
}
func Fn5879(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[196]))
	d = *(*int32)(unsafe.Add(a, _consts[197]))
	return base.B2i32(l0 == c) | base.B2i32(l0 == d)
}
func Fn5882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 574)
}
func Fn5886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6815) < 2)
}
func Fn5889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 544)
}
func Fn5897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 536)
}
func Fn5900(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[198]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = b | 1
	Fn5894(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn5902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4977) < 2)
}
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != l1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		return base.B2i32(c == l1)
	}
	return 1
}
func Fn5924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	return
}
func Fn5926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	return
}
func Fn5931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l1
	return
}
func Fn5932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	return
}
func Fn5934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4984)
}
func Fn5943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4981) < 2)
}
func Fn5946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 572)
}
func Fn5949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 712)
}
func Fn5950(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	*(*int32)(unsafe.Add(a, _consts[201])) = b
	Fn25600(m, 82766616, 3)
	a = m.M
	return
}
func Fn5952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 646)
}
func Fn5954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4977) < 9) & base.B2i32(uint32(a+-4984) < 4294967291)
}
func Fn5956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4939) < 2264) & base.B2i32(uint32(a+-4954) < 4294967283) & (base.B2i32(uint32(a+-4977) < 4294967275) & base.B2i32(uint32(a+-7201) < 4294965074))
}
func Fn5958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7113) < 2)
}
func Fn5960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5317) < 2)
}
func Fn5966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1451) < 2)
}
func Fn5981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1233) < 2)
}
func Fn5983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7043) < 2)
}
func Fn5994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3270)
}
func Fn6003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4122)
}
func Fn6004(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	Fn25600(m, 82770764, 1)
	a = m.M
	return
}
func Fn6006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4459) < 2)
}
func Fn6012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4212)
}
func Fn6013(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = b
	Fn25600(m, 82770768, 1)
	a = m.M
	return
}
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4208)
}
func Fn6019(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[204])) = b
	Fn25600(m, 82770772, 1)
	a = m.M
	return
}
func Fn6024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4214)
}
func Fn6025(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[205])) = b
	Fn25600(m, 82770776, 1)
	a = m.M
	return
}
func Fn6032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4210)
}
func Fn6038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4206)
}
func Fn6039(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[206])) = b
	Fn25600(m, 82770780, 1)
	a = m.M
	return
}
func Fn6040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5025) < 38)
}
func Fn6052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5063) < 2)
}
func Fn6056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5027) < 2)
}
func Fn6057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5029) < 2)
}
func Fn6065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6769) < 2)
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5049) < 2)
}
func Fn6072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5058)
}
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5056)
}
func Fn6080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5027) < 31) & base.B2i32(uint32(a+-5049) < 4294967278) & base.B2i32(uint32(a+-5056) < 4294967293)
}
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1454)
}
func Fn6085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 658)
}
func Fn6086(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[207])) = b
	*(*int32)(unsafe.Add(a, _consts[208])) = b
	*(*int32)(unsafe.Add(a, _consts[209])) = b
	Fn25600(m, 82774152, 3)
	a = m.M
	return
}
func Fn6186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1239) < 2)
}
func Fn6201(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		d = c
		goto a
	}
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	return e
}
func Fn6213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5032)
}
func Fn6214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5038)
}
func Fn6215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5036)
}
func Fn6216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5042)
}
func Fn6224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 612)
}
func Fn6233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5040)
}
func Fn6250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5053) < 2)
}
func Fn6257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5046)
}
func Fn6280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5044)
}
func Fn6304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5060)
}
func Fn6317(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5034)
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5051) < 2)
}
func Fn6343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5031) < 18)
}
func Fn6346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7171) < 2)
}
func Fn6352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5705) < 2)
}
func Fn6354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5026) < 30)
}
func Fn6360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3314)
}
func Fn6361(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	Fn25600(m, 82789492, 1)
	a = m.M
	return
}
func Fn6365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3374)
}
func Fn6366(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	Fn25600(m, 82789496, 1)
	a = m.M
	return
}
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4232)
}
func Fn6371(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[212])) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	Fn25600(m, 82789500, 2)
	a = m.M
	return
}
func Fn6375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3310)
}
func Fn6376(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[214])) = b
	Fn25600(m, 82789508, 1)
	a = m.M
	return
}
func Fn6380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4126)
}
func Fn6381(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[215])) = b
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	Fn25600(m, 82789764, 2)
	a = m.M
	return
}
func Fn6383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4467) < 2)
}
func Fn6390(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3340)
}
func Fn6391(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[217])) = b
	Fn25600(m, 82789772, 1)
	a = m.M
	return
}
func Fn6395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4230)
}
func Fn6396(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = b
	*(*int32)(unsafe.Add(a, _consts[219])) = b
	Fn25600(m, 82789776, 2)
	a = m.M
	return
}
func Fn6400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3364)
}
func Fn6401(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[220])) = b
	Fn25600(m, 82789784, 1)
	a = m.M
	return
}
func Fn6405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3334)
}
func Fn6406(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = b
	Fn25600(m, 82789788, 1)
	a = m.M
	return
}
func Fn6410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3362)
}
func Fn6411(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[222])) = b
	Fn25600(m, 82789792, 1)
	a = m.M
	return
}
func Fn6415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3306)
}
func Fn6416(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[223])) = b
	Fn25600(m, 82789796, 1)
	a = m.M
	return
}
func Fn6420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3308)
}
func Fn6421(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[224])) = b
	Fn25600(m, 82789800, 1)
	a = m.M
	return
}
func Fn6425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3326)
}
func Fn6426(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	Fn25600(m, 82789804, 1)
	a = m.M
	return
}
func Fn6430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3324)
}
func Fn6431(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[226])) = b
	Fn25600(m, 82789808, 1)
	a = m.M
	return
}
func Fn6435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3322)
}
func Fn6436(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[227])) = b
	Fn25600(m, 82789812, 1)
	a = m.M
	return
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3328)
}
func Fn6441(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = b
	Fn25600(m, 82789816, 1)
	a = m.M
	return
}
func Fn6445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3366)
}
func Fn6446(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[229])) = b
	Fn25600(m, 82789820, 1)
	a = m.M
	return
}
func Fn6450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3336)
}
func Fn6451(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[230])) = b
	Fn25600(m, 82789824, 1)
	a = m.M
	return
}
func Fn6455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3330)
}
func Fn6456(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[231])) = b
	Fn25600(m, 82789828, 1)
	a = m.M
	return
}
func Fn6460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3346)
}
func Fn6461(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[232])) = b
	Fn25600(m, 82789832, 1)
	a = m.M
	return
}
func Fn6465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3348)
}
func Fn6466(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[233])) = b
	Fn25600(m, 82789836, 1)
	a = m.M
	return
}
func Fn6470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3350)
}
func Fn6471(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[234])) = b
	Fn25600(m, 82789840, 1)
	a = m.M
	return
}
func Fn6475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3378)
}
func Fn6476(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[235])) = b
	Fn25600(m, 82789844, 1)
	a = m.M
	return
}
func Fn6480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3318)
}
func Fn6481(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[236])) = b
	Fn25600(m, 82789848, 1)
	a = m.M
	return
}
func Fn6485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3316)
}
func Fn6486(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[237])) = b
	Fn25600(m, 82789852, 1)
	a = m.M
	return
}
func Fn6490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3320)
}
func Fn6491(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[238])) = b
	Fn25600(m, 82789856, 1)
	a = m.M
	return
}
func Fn6495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3368)
}
func Fn6496(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[239])) = b
	Fn25600(m, 82789860, 1)
	a = m.M
	return
}
func Fn6500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3376)
}
func Fn6501(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[240])) = b
	Fn25600(m, 82789864, 1)
	a = m.M
	return
}
func Fn6505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3370)
}
func Fn6506(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = b
	Fn25600(m, 82789868, 1)
	a = m.M
	return
}
func Fn6510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3372)
}
func Fn6511(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = b
	Fn25600(m, 82789872, 1)
	a = m.M
	return
}
func Fn6515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4128)
}
func Fn6516(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[243])) = b
	*(*int32)(unsafe.Add(a, _consts[244])) = b
	Fn25600(m, 82790132, 2)
	a = m.M
	return
}
func Fn6518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4469) < 2)
}
func Fn6523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 3304)
}
func Fn6524(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[245])) = b
	Fn25600(m, 82790140, 1)
	a = m.M
	return
}
func Fn6529(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[246])) = b
	Fn25600(m, 82790144, 1)
	a = m.M
	return
}
func Fn6534(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[247])) = b
	Fn25600(m, 82790148, 1)
	a = m.M
	return
}
func Fn6539(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[248])) = b
	*(*int32)(unsafe.Add(a, _consts[249])) = b
	*(*int32)(unsafe.Add(a, _consts[250])) = b
	Fn25600(m, 82790152, 3)
	a = m.M
	return
}
func Fn6544(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[251])) = b
	Fn25600(m, 82790164, 1)
	a = m.M
	return
}
func Fn6549(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[252])) = b
	Fn25600(m, 82790168, 1)
	a = m.M
	return
}
func Fn6554(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[253])) = b
	Fn25600(m, 82790172, 1)
	a = m.M
	return
}
func Fn6559(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[254])) = b
	Fn25600(m, 82790176, 1)
	a = m.M
	return
}
func Fn6564(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[255])) = b
	Fn25600(m, 82790180, 1)
	a = m.M
	return
}
func Fn6569(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[256])) = b
	Fn25600(m, 82790184, 1)
	a = m.M
	return
}
func Fn6574(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[257])) = b
	Fn25600(m, 82790188, 1)
	a = m.M
	return
}
func Fn6579(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[258])) = b
	Fn25600(m, 82790192, 1)
	a = m.M
	return
}
func Fn6586(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[259])) = b
	Fn25600(m, 82790452, 1)
	a = m.M
	return
}
func Fn6593(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[260])) = b
	Fn25600(m, 82790708, 1)
	a = m.M
	return
}
func Fn6594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn6599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7835) < 116)
}
func Fn6601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn6613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5771) < 84)
}
func Fn6631(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[261]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[261])) = b | 1
	Fn6628(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn6632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5855) < 30)
}
func Fn6678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7835) < 210) & base.B2i32(uint32(a+-8039) < 4294967208) & base.B2i32(uint32(a+-8043) < 4294967294)
}
func Fn6687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5771) < 2064) & base.B2i32(uint32(a+-7641) < 4294965510) & base.B2i32(uint32(a+-7833) < 4294967128)
}
func Fn6767(m *base.Module, l0 int32) int32 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0)+40))
	return base.F64_ne(a, float64(2.2250738585072014e-308))
}
func Fn6774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8283) < 2)
}
func Fn6879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8277) < 2)
}
func Fn6883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8279) < 2)
}
func Fn6946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5027) < 2808) & base.B2i32(uint32(a+-5771) < 4294966587) & base.B2i32(a != 5055) & (base.B2i32(uint32(a+-7641) < 4294965510) & base.B2i32(uint32(a+-7833) < 4294967128))
}
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7201) < 2)
}
func Fn6985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8203) < 2)
}
func Fn6987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8287) < 2)
}
func Fn7466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8281) < 2)
}
func Fn7561(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[262])) = b
	*(*int32)(unsafe.Add(a, _consts[263])) = b
	*(*int32)(unsafe.Add(a, _consts[264])) = b
	Fn25600(m, 82833168, 3)
	a = m.M
	return
}
func Fn7622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8211) < 2)
}
func Fn7750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn7759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1213) < 70)
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4257) < 2072) & base.B2i32(uint32(a+-6327) < 4294965230)
}
func Fn7770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn7783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4258) < 2071) & base.B2i32(uint32(a+-6327) < 4294965229)
}
func Fn7789(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[265])) = b
	Fn25600(m, 82840100, 1)
	a = m.M
	return
}
func Fn7836(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[266])) = b
	*(*int32)(unsafe.Add(a, _consts[267])) = b
	Fn25600(m, 82841652, 2)
	a = m.M
	return
}
func Fn7930(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[268])) = b
	Fn25600(m, 82845680, 1)
	a = m.M
	return
}
func Fn8043(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[269])) = b
	*(*int32)(unsafe.Add(a, _consts[270])) = b
	*(*int32)(unsafe.Add(a, _consts[271])) = b
	Fn25600(m, 82850240, 3)
	a = m.M
	return
}
func Fn8046(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[272])) = b
	*(*int32)(unsafe.Add(a, _consts[273])) = b
	*(*int32)(unsafe.Add(a, _consts[274])) = b
	Fn25600(m, 82850520, 3)
	a = m.M
	return
}
func Fn8104(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[275])) = b
	*(*int32)(unsafe.Add(a, _consts[276])) = b
	*(*int32)(unsafe.Add(a, _consts[277])) = b
	Fn25600(m, 82855968, 3)
	a = m.M
	return
}
func Fn8114(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[278])) = b
	Fn25600(m, 82856876, 1)
	a = m.M
	return
}
func Fn8126(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[279])) = b
	Fn25600(m, 82857184, 1)
	a = m.M
	return
}
func Fn8138(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[280])) = b
	Fn25600(m, 82857488, 1)
	a = m.M
	return
}
func Fn8145(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[281])) = b
	Fn25600(m, 82857756, 1)
	a = m.M
	return
}
func Fn8149(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[282])) = b
	Fn25600(m, 82857776, 1)
	a = m.M
	return
}
func Fn8178(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[283])) = b
	Fn25600(m, 82859084, 1)
	a = m.M
	return
}
func Fn8183(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[284])) = b
	Fn25600(m, 82859088, 1)
	a = m.M
	return
}
func Fn8188(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[285])) = b
	Fn25600(m, 82859092, 1)
	a = m.M
	return
}
func Fn8193(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[286])) = b
	Fn25600(m, 82859096, 1)
	a = m.M
	return
}
func Fn8198(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[287])) = b
	Fn25600(m, 82859100, 1)
	a = m.M
	return
}
func Fn8208(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[288])) = b
	Fn25600(m, 82859104, 1)
	a = m.M
	return
}
func Fn8214(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[289])) = b
	Fn25600(m, 82859108, 1)
	a = m.M
	return
}
func Fn8219(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[290])) = b
	Fn25600(m, 82859112, 1)
	a = m.M
	return
}
func Fn8225(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[291])) = b
	*(*int32)(unsafe.Add(a, _consts[292])) = b
	Fn25600(m, 82859116, 2)
	a = m.M
	return
}
func Fn8231(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[293])) = b
	Fn25600(m, 82859124, 1)
	a = m.M
	return
}
func Fn8236(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[294])) = b
	Fn25600(m, 82859128, 1)
	a = m.M
	return
}
func Fn8242(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[295])) = b
	Fn25600(m, 82859132, 1)
	a = m.M
	return
}
func Fn8247(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[296])) = b
	Fn25600(m, 82859136, 1)
	a = m.M
	return
}
func Fn8254(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[297])) = b
	Fn25600(m, 82859140, 1)
	a = m.M
	return
}
func Fn8315(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[298])) = b
	Fn25600(m, 82863928, 1)
	a = m.M
	return
}
func Fn8320(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[299])) = b
	Fn25600(m, 82863932, 1)
	a = m.M
	return
}
func Fn8369(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[300])) = b
	Fn25600(m, 82866840, 1)
	a = m.M
	return
}
func Fn8378(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[301])) = b
	Fn25600(m, 82866844, 1)
	a = m.M
	return
}
func Fn8392(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[302])) = b
	*(*int32)(unsafe.Add(a, _consts[303])) = b
	*(*int32)(unsafe.Add(a, _consts[304])) = b
	Fn25600(m, 82867392, 3)
	a = m.M
	return
}
func Fn8400(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[305])) = b
	*(*int32)(unsafe.Add(a, _consts[306])) = b
	*(*int32)(unsafe.Add(a, _consts[307])) = b
	Fn25600(m, 82867408, 3)
	a = m.M
	return
}
func Fn8403(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[308])) = b
	*(*int32)(unsafe.Add(a, _consts[309])) = b
	*(*int32)(unsafe.Add(a, _consts[310])) = b
	Fn25600(m, 82867688, 3)
	a = m.M
	return
}
func Fn8408(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[311])) = b
	Fn25600(m, 82867700, 1)
	a = m.M
	return
}
func Fn8413(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[312])) = b
	Fn25600(m, 82867704, 1)
	a = m.M
	return
}
func Fn8422(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[313]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[313])) = b | 1
	Fn8416(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn8424(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[314])) = b
	*(*int32)(unsafe.Add(a, _consts[315])) = b
	*(*int32)(unsafe.Add(a, _consts[316])) = b
	Fn25600(m, 82867964, 3)
	a = m.M
	return
}
func Fn8430(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[317]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[317])) = b | 1
	Fn8428(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn8432(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[318])) = b
	*(*int32)(unsafe.Add(a, _consts[319])) = b
	Fn25600(m, 82868228, 2)
	a = m.M
	return
}
func Fn8437(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[320])) = b
	Fn25600(m, 82868236, 1)
	a = m.M
	return
}
func Fn8482(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[321])) = b
	*(*int32)(unsafe.Add(a, _consts[322])) = b
	Fn25600(m, 82869036, 2)
	a = m.M
	return
}
func Fn8489(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[323])) = b
	Fn25600(m, 82869300, 1)
	a = m.M
	return
}
func Fn8502(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[324])) = b
	Fn25600(m, 82869812, 1)
	a = m.M
	return
}
func Fn8505(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[325]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[325])) = b | 1
	Fn8504(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn8507(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[326])) = b
	Fn25600(m, 82870068, 1)
	a = m.M
	return
}
func Fn8515(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[327])) = b
	Fn25600(m, 82870324, 1)
	a = m.M
	return
}
func Fn8520(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[328])) = b
	Fn25600(m, 82870840, 1)
	a = m.M
	return
}
func Fn8524(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[329]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[329])) = b | 1
	Fn8522(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn8535(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[330])) = b
	*(*int32)(unsafe.Add(a, _consts[331])) = b
	*(*uint8)(unsafe.Add(a, _consts[332])) = uint8(b)
	Fn25600(m, 82871452, 2)
	a = m.M
	return
}
func Fn8543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6351) < 922) & base.B2i32(uint32(a+-7261) < 4294966388) & base.B2i32(uint32(a+-7267) < 4294967292)
}
func Fn8580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7225) < 40) & base.B2i32(uint32(a+-7263) < 4294967260)
}
func Fn8586(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[333])) = b
	*(*int32)(unsafe.Add(a, _consts[334])) = b
	*(*int32)(unsafe.Add(a, _consts[335])) = b
	Fn25600(m, 82874768, 3)
	a = m.M
	return
}
func Fn8595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6349) < 918) & base.B2i32(uint32(a+-7265) < 4294966382)
}
func Fn8614(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[336])) = b
	*(*int32)(unsafe.Add(a, _consts[337])) = b
	Fn25600(m, 82877004, 2)
	a = m.M
	return
}
func Fn8628(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[338])) = b
	*(*int32)(unsafe.Add(a, _consts[339])) = b
	Fn25600(m, 82877596, 2)
	a = m.M
	return
}
func Fn8634(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[340])) = b
	*(*int32)(unsafe.Add(a, _consts[341])) = b
	Fn25600(m, 82877860, 2)
	a = m.M
	return
}
func Fn8653(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[342])) = b
	Fn25600(m, 82878668, 1)
	a = m.M
	return
}
func Fn8666(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[343]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[343])) = b | 1
	Fn8662(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn8668(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[344])) = b
	*(*int32)(unsafe.Add(a, _consts[345])) = b
	*(*int32)(unsafe.Add(a, _consts[346])) = b
	Fn25600(m, 82879708, 3)
	a = m.M
	return
}
func Fn8695(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[347])) = b
	Fn25600(m, 82880492, 1)
	a = m.M
	return
}
func Fn8701(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[348])) = b
	*(*int32)(unsafe.Add(a, _consts[349])) = b
	Fn25600(m, 82880748, 2)
	a = m.M
	return
}
func Fn8707(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[350])) = b
	*(*int32)(unsafe.Add(a, _consts[351])) = b
	Fn25600(m, 82881012, 2)
	a = m.M
	return
}
func Fn8713(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[352])) = b
	*(*int32)(unsafe.Add(a, _consts[353])) = b
	Fn25600(m, 82881276, 2)
	a = m.M
	return
}
func Fn8719(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[354])) = b
	*(*int32)(unsafe.Add(a, _consts[355])) = b
	Fn25600(m, 82881540, 2)
	a = m.M
	return
}
func Fn8725(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[356])) = b
	*(*int32)(unsafe.Add(a, _consts[357])) = b
	Fn25600(m, 82881804, 2)
	a = m.M
	return
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn8756(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[358])) = b
	*(*int32)(unsafe.Add(a, _consts[359])) = b
	Fn25600(m, 82883116, 2)
	a = m.M
	return
}
func Fn8762(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[360])) = b
	*(*int32)(unsafe.Add(a, _consts[361])) = b
	Fn25600(m, 82883380, 2)
	a = m.M
	return
}
func Fn8768(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[362])) = b
	*(*int32)(unsafe.Add(a, _consts[363])) = b
	Fn25600(m, 82883644, 2)
	a = m.M
	return
}
func Fn8774(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[364])) = b
	*(*int32)(unsafe.Add(a, _consts[365])) = b
	*(*int32)(unsafe.Add(a, _consts[366])) = b
	Fn25600(m, 82884164, 3)
	a = m.M
	return
}
func Fn8783(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[367])) = b
	*(*int32)(unsafe.Add(a, _consts[368])) = b
	Fn25600(m, 82884428, 2)
	a = m.M
	return
}
func Fn8790(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[369])) = b
	Fn25600(m, 82884692, 1)
	a = m.M
	return
}
func Fn8797(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[370])) = b
	Fn25600(m, 82884948, 1)
	a = m.M
	return
}
func Fn8804(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[371])) = b
	Fn25600(m, 82885204, 1)
	a = m.M
	return
}
func Fn8810(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[372])) = b
	*(*int32)(unsafe.Add(a, _consts[373])) = b
	Fn25600(m, 82885460, 2)
	a = m.M
	return
}
func Fn8821(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[374])) = b
	Fn25600(m, 82885724, 1)
	a = m.M
	return
}
func Fn8828(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[375])) = b
	Fn25600(m, 82885980, 1)
	a = m.M
	return
}
func Fn8835(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[376])) = b
	*(*int32)(unsafe.Add(a, _consts[377])) = b
	*(*int32)(unsafe.Add(a, _consts[378])) = b
	Fn25600(m, 82886236, 3)
	a = m.M
	return
}
func Fn8842(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[379])) = b
	*(*int32)(unsafe.Add(a, _consts[380])) = b
	Fn25600(m, 82886500, 2)
	a = m.M
	return
}
func Fn8849(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[381])) = b
	*(*int32)(unsafe.Add(a, _consts[382])) = b
	Fn25600(m, 82886764, 2)
	a = m.M
	return
}
func Fn8855(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[383])) = b
	*(*int32)(unsafe.Add(a, _consts[384])) = b
	Fn25600(m, 82887028, 2)
	a = m.M
	return
}
func Fn8862(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[385])) = b
	*(*int32)(unsafe.Add(a, _consts[386])) = b
	*(*int32)(unsafe.Add(a, _consts[387])) = b
	Fn25600(m, 82887292, 3)
	a = m.M
	return
}
func Fn8868(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[388])) = b
	*(*int32)(unsafe.Add(a, _consts[389])) = b
	Fn25600(m, 82887556, 2)
	a = m.M
	return
}
func Fn8874(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[390])) = b
	*(*int32)(unsafe.Add(a, _consts[391])) = b
	Fn25600(m, 82887820, 2)
	a = m.M
	return
}
func Fn8880(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[392])) = b
	*(*int32)(unsafe.Add(a, _consts[393])) = b
	Fn25600(m, 82888084, 2)
	a = m.M
	return
}
func Fn8886(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[394])) = b
	*(*int32)(unsafe.Add(a, _consts[395])) = b
	Fn25600(m, 82888348, 2)
	a = m.M
	return
}
func Fn8892(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[396])) = b
	*(*int32)(unsafe.Add(a, _consts[397])) = b
	Fn25600(m, 82888612, 2)
	a = m.M
	return
}
func Fn8898(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[398])) = b
	*(*int32)(unsafe.Add(a, _consts[399])) = b
	Fn25600(m, 82888876, 2)
	a = m.M
	return
}
func Fn8905(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[400])) = b
	*(*int32)(unsafe.Add(a, _consts[401])) = b
	Fn25600(m, 82889144, 2)
	a = m.M
	return
}
func Fn8911(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[402])) = b
	*(*int32)(unsafe.Add(a, _consts[403])) = b
	*(*int32)(unsafe.Add(a, _consts[404])) = b
	Fn25600(m, 82889152, 3)
	a = m.M
	return
}
func Fn8917(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[405])) = b
	*(*int32)(unsafe.Add(a, _consts[406])) = b
	Fn25600(m, 82889420, 2)
	a = m.M
	return
}
func Fn8926(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[407])) = b
	*(*int32)(unsafe.Add(a, _consts[408])) = b
	Fn25600(m, 82889684, 2)
	a = m.M
	return
}
func Fn8931(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[409])) = b
	*(*int32)(unsafe.Add(a, _consts[410])) = b
	Fn25600(m, 82889948, 2)
	a = m.M
	return
}
func Fn8936(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[411])) = b
	*(*int32)(unsafe.Add(a, _consts[412])) = b
	Fn25600(m, 82890212, 2)
	a = m.M
	return
}
func Fn8941(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[413])) = b
	*(*int32)(unsafe.Add(a, _consts[414])) = b
	Fn25600(m, 82890476, 2)
	a = m.M
	return
}
func Fn8947(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[415])) = b
	*(*int32)(unsafe.Add(a, _consts[416])) = b
	Fn25600(m, 82890740, 2)
	a = m.M
	return
}
func Fn8953(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[417])) = b
	*(*int32)(unsafe.Add(a, _consts[418])) = b
	*(*int32)(unsafe.Add(a, _consts[419])) = b
	Fn25600(m, 82891260, 3)
	a = m.M
	return
}
func Fn8964(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[420])) = b
	*(*int32)(unsafe.Add(a, _consts[421])) = b
	Fn25600(m, 82891524, 2)
	a = m.M
	return
}
func Fn8970(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[422])) = b
	*(*int32)(unsafe.Add(a, _consts[423])) = b
	*(*int32)(unsafe.Add(a, _consts[424])) = b
	Fn25600(m, 82892044, 3)
	a = m.M
	return
}
func Fn8979(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[425])) = b
	*(*int32)(unsafe.Add(a, _consts[426])) = b
	Fn25600(m, 82892308, 2)
	a = m.M
	return
}
func Fn8985(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[427])) = b
	*(*int32)(unsafe.Add(a, _consts[428])) = b
	Fn25600(m, 82892572, 2)
	a = m.M
	return
}
func Fn8995(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[429])) = b
	*(*int32)(unsafe.Add(a, _consts[430])) = b
	*(*int32)(unsafe.Add(a, _consts[431])) = b
	Fn25600(m, 82893104, 3)
	a = m.M
	return
}
func Fn9002(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[432])) = b
	Fn25600(m, 82893372, 1)
	a = m.M
	return
}
func Fn9003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn9005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1213) < 70)
}
func Fn9054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3137) < 498)
}
func Fn9062(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[433])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[434])) = b
	Fn25600(m, 82896524, 1)
	a = m.M
	return
}
func Fn9066(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[435]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[435])) = b | 1
	Fn9064(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9074(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[436]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[436])) = b | 1
	Fn9071(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9081(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[437])) = b
	Fn25600(m, 82897332, 1)
	a = m.M
	return
}
func Fn9094(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[438]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[438])) = b | 1
	Fn9091(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9096(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[439])) = b
	*(*int32)(unsafe.Add(a, _consts[440])) = b
	Fn25600(m, 82897860, 2)
	a = m.M
	return
}
func Fn9107(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[441])) = b
	Fn25600(m, 82898124, 1)
	a = m.M
	return
}
func Fn9113(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[442]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[442])) = b | 1
	Fn9109(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9134(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[443]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[443])) = b | 1
	Fn9133(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9136(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[444])) = b
	*(*int32)(unsafe.Add(a, _consts[445])) = b
	Fn25600(m, 82899692, 2)
	a = m.M
	return
}
func Fn9160(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[446])) = b
	*(*int32)(unsafe.Add(a, _consts[447])) = b
	*(*int32)(unsafe.Add(a, _consts[448])) = b
	Fn25600(m, 82901500, 3)
	a = m.M
	return
}
func Fn9187(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[449])) = b
	*(*int32)(unsafe.Add(a, _consts[450])) = b
	Fn25600(m, 82902544, 2)
	a = m.M
	return
}
func Fn9209(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[451])) = b
	*(*int32)(unsafe.Add(a, _consts[452])) = b
	*(*int32)(unsafe.Add(a, _consts[453])) = b
	Fn25600(m, 82903584, 3)
	a = m.M
	return
}
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4171) < 156) & base.B2i32(uint32(a+-4191) < 4294967284) & base.B2i32(uint32(a+-4199) < 4294967294) & (base.B2i32(uint32(a+-4225) < 4294967272) & base.B2i32(uint32(a+-4325) < 4294967198))
}
func Fn9231(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[454])) = b
	*(*int32)(unsafe.Add(a, _consts[455])) = b
	Fn25600(m, 82904692, 2)
	a = m.M
	return
}
func Fn9254(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[456])) = b
	*(*int32)(unsafe.Add(a, _consts[457])) = b
	Fn25600(m, 82905732, 2)
	a = m.M
	return
}
func Fn9275(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[458])) = b
	*(*int32)(unsafe.Add(a, _consts[459])) = b
	Fn25600(m, 82906772, 2)
	a = m.M
	return
}
func Fn9299(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[460])) = b
	*(*int32)(unsafe.Add(a, _consts[461])) = b
	Fn25600(m, 82907812, 2)
	a = m.M
	return
}
func Fn9332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1407) < 90)
}
func Fn9334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1407) < 90)
}
func Fn9340(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[462])) = b
	Fn25600(m, 82909532, 1)
	a = m.M
	return
}
func Fn9366(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[463]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[463])) = b | 1
	Fn9033(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1844)
}
func Fn9420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5305) < 12) & base.B2i32(uint32(a+-5315) < 4294967294)
}
func Fn9458(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[464]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[464])) = b | 1
	Fn9441(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9460(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[465])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[466])) = b
	Fn25600(m, 82913888, 1)
	a = m.M
	return
}
func Fn9468(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[467]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[467])) = b | 1
	Fn9463(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9470(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[468])) = b
	Fn25600(m, 82914152, 1)
	a = m.M
	return
}
func Fn9492(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[469])) = b
	Fn25600(m, 82914940, 1)
	a = m.M
	return
}
func Fn9510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l2
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn9512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6633) < 2)
}
func Fn9519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6611) < 2)
}
func Fn9539(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[470])) = b
	*(*int32)(unsafe.Add(a, _consts[471])) = b
	*(*int32)(unsafe.Add(a, _consts[472])) = b
	Fn25600(m, 82917104, 3)
	a = m.M
	return
}
func Fn9564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7035) < 304) & base.B2i32(uint32(a+-7337) < 4294966996)
}
func Fn9614(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[473]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[473])) = b | 1
	Fn9604(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn9626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, _consts[474]))
	return base.B2i32(b == c)
}
func Fn9627(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, _consts[475]))
	return base.B2i32(b == c)
}
func Fn9659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != l1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		return base.B2i32(c == l1)
	}
	return 1
}
func Fn9674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5259) < 2)
}
func Fn9680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn9688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6077) < 58)
}
func Fn9689(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[476])) = b
	Fn25600(m, 82923092, 1)
	a = m.M
	return
}
func Fn9717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6083) < 2)
}
func Fn10057(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[477]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[477])) = b | 1
	Fn9788(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10073(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[478])) = b
	*(*int32)(unsafe.Add(a, _consts[479])) = b
	Fn25600(m, 82944224, 2)
	a = m.M
	return
}
func Fn10124(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[480]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[480])) = b | 1
	Fn10119(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10126(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[481])) = b
	Fn25600(m, 82946324, 1)
	a = m.M
	return
}
func Fn10134(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[482]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[482])) = b | 1
	Fn10128(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10136(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[483])) = b
	*(*int32)(unsafe.Add(a, _consts[484])) = b
	Fn25600(m, 82946836, 2)
	a = m.M
	return
}
func Fn10146(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[485]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[485])) = b | 1
	Fn10141(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10148(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[486])) = b
	Fn25600(m, 82947100, 1)
	a = m.M
	return
}
func Fn10161(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[487])) = b
	Fn25600(m, 82947356, 1)
	a = m.M
	return
}
func Fn10169(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[488]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[488])) = b | 1
	Fn10163(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10186(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[489]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[489])) = b | 1
	Fn10179(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10188(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[490])) = b
	*(*int32)(unsafe.Add(a, _consts[491])) = b
	Fn25600(m, 82948404, 2)
	a = m.M
	return
}
func Fn10207(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[492])) = b
	Fn25600(m, 82948924, 1)
	a = m.M
	return
}
func Fn10214(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[493])) = b
	Fn25600(m, 82949184, 1)
	a = m.M
	return
}
func Fn10223(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[494])) = b
	Fn25600(m, 82949444, 1)
	a = m.M
	return
}
func Fn10230(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[495])) = b
	Fn25600(m, 82949700, 1)
	a = m.M
	return
}
func Fn10236(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[496])) = b
	*(*int32)(unsafe.Add(a, _consts[497])) = b
	*(*int32)(unsafe.Add(a, _consts[498])) = b
	Fn25600(m, 82949968, 3)
	a = m.M
	return
}
func Fn10251(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[499])) = b
	*(*int32)(unsafe.Add(a, _consts[500])) = b
	*(*int32)(unsafe.Add(a, _consts[501])) = b
	Fn25600(m, 82950796, 2)
	a = m.M
	return
}
func Fn10261(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[502])) = b
	*(*int32)(unsafe.Add(a, _consts[503])) = b
	Fn25600(m, 82952036, 2)
	a = m.M
	return
}
func Fn10267(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[504])) = b
	*(*int32)(unsafe.Add(a, _consts[505])) = b
	Fn25600(m, 82952556, 2)
	a = m.M
	return
}
func Fn10292(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[506])) = b
	Fn25600(m, 82953336, 1)
	a = m.M
	return
}
func Fn10325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	return
}
func Fn10326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	return
}
func Fn10331(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[507])) = b
	Fn25600(m, 82954456, 1)
	a = m.M
	return
}
func Fn10386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	return
}
func Fn10387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	return
}
func Fn10446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6643) < 754) & base.B2i32(uint32(a+-7395) < 4294966546)
}
func Fn10473(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[508])) = b
	Fn25600(m, 82960260, 1)
	a = m.M
	return
}
func Fn10478(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[509])) = b
	Fn25600(m, 82960516, 1)
	a = m.M
	return
}
func Fn10493(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[510])) = b
	*(*int32)(unsafe.Add(a, _consts[511])) = b
	Fn25600(m, 82961404, 2)
	a = m.M
	return
}
func Fn10499(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[512]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[512])) = b | 1
	Fn10498(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10501(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[513])) = b
	Fn25600(m, 82961680, 1)
	a = m.M
	return
}
func Fn10510(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[514])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[515])) = b
	Fn25600(m, 82962212, 1)
	a = m.M
	return
}
func Fn10542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1409) < 6)
}
func Fn10543(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[516])) = b
	Fn25600(m, 82963812, 1)
	a = m.M
	return
}
func Fn10558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1427) < 2)
}
func Fn10571(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[517])) = b
	*(*int32)(unsafe.Add(a, _consts[518])) = b
	Fn25600(m, 82966836, 2)
	a = m.M
	return
}
func Fn10578(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[519])) = b
	*(*int32)(unsafe.Add(a, _consts[520])) = b
	Fn25600(m, 82967620, 2)
	a = m.M
	return
}
func Fn10594(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[521])) = b
	*(*int32)(unsafe.Add(a, _consts[522])) = b
	*(*int32)(unsafe.Add(a, _consts[523])) = b
	Fn25600(m, 82969036, 3)
	a = m.M
	return
}
func Fn10653(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[524])) = b
	Fn25600(m, 82972224, 1)
	a = m.M
	return
}
func Fn10670(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[525]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[525])) = b | 1
	Fn10669(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10672(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[526])) = b
	*(*int32)(unsafe.Add(a, _consts[527])) = b
	Fn25600(m, 82973380, 2)
	a = m.M
	return
}
func Fn10677(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[528])) = b
	*(*int32)(unsafe.Add(a, _consts[529])) = b
	*(*int32)(unsafe.Add(a, _consts[530])) = b
	Fn25600(m, 82973912, 3)
	a = m.M
	return
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn10717(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[531])) = b
	*(*int32)(unsafe.Add(a, _consts[532])) = b
	*(*int32)(unsafe.Add(a, _consts[533])) = b
	Fn25600(m, 82975864, 3)
	a = m.M
	return
}
func Fn10797(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[534]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[534])) = b | 1
	Fn10796(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10799(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[535])) = b
	Fn25600(m, 82979804, 1)
	a = m.M
	return
}
func Fn10873(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[536]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[536])) = b | 1
	Fn10835(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn10906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5067) < 1708) & base.B2i32(uint32(a+-6773) < 4294965592)
}
func Fn10913(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[537])) = b
	Fn25600(m, 82990460, 1)
	a = m.M
	return
}
func Fn10917(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[538])) = b
	Fn25600(m, 82990464, 1)
	a = m.M
	return
}
func Fn10925(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[539])) = b
	Fn25600(m, 82990468, 1)
	a = m.M
	return
}
func Fn10929(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[540])) = b
	Fn25600(m, 82990472, 1)
	a = m.M
	return
}
func Fn10933(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[541])) = b
	Fn25600(m, 82990476, 1)
	a = m.M
	return
}
func Fn10937(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[542])) = b
	Fn25600(m, 82990480, 1)
	a = m.M
	return
}
func Fn10941(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[543])) = b
	Fn25600(m, 82990484, 1)
	a = m.M
	return
}
func Fn10945(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[544])) = b
	Fn25600(m, 82990488, 1)
	a = m.M
	return
}
func Fn10951(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[545])) = b
	Fn25600(m, 82990492, 1)
	a = m.M
	return
}
func Fn10955(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[546])) = b
	Fn25600(m, 82990496, 1)
	a = m.M
	return
}
func Fn10959(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[547])) = b
	Fn25600(m, 82990500, 1)
	a = m.M
	return
}
func Fn10964(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[548])) = b
	*(*int32)(unsafe.Add(a, _consts[549])) = b
	Fn25600(m, 82990756, 2)
	a = m.M
	return
}
func Fn10973(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[550])) = b
	*(*int32)(unsafe.Add(a, _consts[551])) = b
	Fn25600(m, 82990764, 2)
	a = m.M
	return
}
func Fn10977(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[552])) = b
	Fn25600(m, 82990772, 1)
	a = m.M
	return
}
func Fn10981(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[553])) = b
	Fn25600(m, 82990776, 1)
	a = m.M
	return
}
func Fn10985(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[554])) = b
	Fn25600(m, 82990780, 1)
	a = m.M
	return
}
func Fn10989(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[555])) = b
	Fn25600(m, 82990784, 1)
	a = m.M
	return
}
func Fn10997(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[556])) = b
	Fn25600(m, 82990792, 1)
	a = m.M
	return
}
func Fn10998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == l1 {
	} else {
		b = 0
		c = *(*int32)(unsafe.Add(a, _consts[11]))
		d = *(*int32)(unsafe.Add(a, _consts[12]))
		e = base.I32_div_s(l0-d, int32(2048))
		*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	}
	return
}
func Fn11003(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[557])) = b
	*(*int32)(unsafe.Add(a, _consts[558])) = b
	*(*int32)(unsafe.Add(a, _consts[559])) = b
	Fn25600(m, 82991328, 3)
	a = m.M
	return
}
func Fn11007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6021) < 1774) & base.B2i32(uint32(a+-7793) < 4294965532)
}
func Fn11044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	return
}
func Fn11054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	return
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	return
}
func Fn11060(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, _consts[104]))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		e = *(*int32)(unsafe.Add(a, uint32(c+d<<3)+16))
		return base.B2i32(uint32(e+-6021) < 8)
	}
	return 0
}
func Fn11260(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[560])) = b
	Fn25600(m, 82998448, 1)
	a = m.M
	return
}
func Fn11331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn11447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4473) < 1496) & base.B2i32(uint32(a+-5923) < 4294965848)
}
func Fn11457(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[561])) = b
	Fn25600(m, 83008156, 1)
	a = m.M
	return
}
func Fn11472(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[562])) = b
	Fn25600(m, 83009196, 1)
	a = m.M
	return
}
func Fn11490(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[563])) = b
	Fn25600(m, 83010492, 1)
	a = m.M
	return
}
func Fn11508(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[564])) = b
	Fn25600(m, 83011020, 1)
	a = m.M
	return
}
func Fn11519(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[565])) = b
	Fn25600(m, 83013332, 1)
	a = m.M
	return
}
func Fn11549(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[566])) = b
	Fn25600(m, 83014388, 1)
	a = m.M
	return
}
func Fn11568(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[567])) = b
	Fn25600(m, 83021060, 1)
	a = m.M
	return
}
func Fn11651(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[568])) = b
	Fn25600(m, 83022180, 1)
	a = m.M
	return
}
func Fn11663(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[569])) = b
	Fn25600(m, 83022700, 1)
	a = m.M
	return
}
func Fn11692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return
}
func Fn11708(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[570]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[570])) = b | 1
	Fn11694(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn11731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn11750(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[571])) = b
	Fn25600(m, 83028072, 1)
	a = m.M
	return
}
func Fn11755(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[572])) = b
	*(*int32)(unsafe.Add(a, _consts[573])) = b
	*(*int32)(unsafe.Add(a, _consts[574])) = b
	Fn25600(m, 83028352, 3)
	a = m.M
	return
}
func Fn11776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn11807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6621) < 142) & base.B2i32(uint32(a+-6755) < 4294967164)
}
func Fn11818(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var b, c, d, e int32
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(l1, l2)
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	return
}
func Fn11844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4737) < 102)
}
func Fn11845(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[575])) = b
	Fn25600(m, 83032148, 1)
	a = m.M
	return
}
func Fn11861(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[576]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[576])) = b | 1
	Fn11853(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn11863(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[577])) = b
	*(*int32)(unsafe.Add(a, _consts[578])) = b
	*(*int32)(unsafe.Add(a, _consts[579])) = b
	Fn25600(m, 83033692, 3)
	a = m.M
	return
}
func Fn11892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1552)
}
func Fn11916(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+13)))
	if c != 0 {
		a = 1
	} else {
		d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+14)))
		a = base.B2i32(d != 0)
	}
	return a
}
func Fn11941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1548)
}
func Fn11983(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[580])) = b
	*(*int32)(unsafe.Add(a, _consts[581])) = b
	*(*int32)(unsafe.Add(a, _consts[582])) = b
	Fn25600(m, 83037340, 3)
	a = m.M
	return
}
func Fn11997(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[583])) = b
	*(*int32)(unsafe.Add(a, _consts[584])) = b
	Fn25600(m, 83037908, 2)
	a = m.M
	return
}
func Fn12038(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 392)
}
func Fn12071(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[585])) = b
	*(*int32)(unsafe.Add(a, _consts[586])) = b
	*(*int32)(unsafe.Add(a, _consts[587])) = b
	Fn25600(m, 83041552, 3)
	a = m.M
	return
}
func Fn12074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a != 4032) & base.B2i32(uint32(a+-4030) < 7)
}
func Fn12076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4679) < 2)
}
func Fn12089(m *base.Module, l0 int32) int32 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0)+24))
	return base.F64_gt(a, float64(0))
}
func Fn12095(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[588]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[588])) = b | 1
	Fn12093(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4383) < 2)
}
func Fn12097(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[589])) = b
	*(*int32)(unsafe.Add(a, _consts[590])) = b
	Fn25600(m, 83042672, 2)
	a = m.M
	return
}
func Fn12105(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[591])) = b
	Fn25600(m, 83043080, 1)
	a = m.M
	return
}
func Fn12108(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[592])) = b
	*(*int32)(unsafe.Add(a, _consts[593])) = b
	*(*int32)(unsafe.Add(a, _consts[594])) = b
	Fn25600(m, 83043352, 3)
	a = m.M
	return
}
func Fn12109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5671) < 2)
}
func Fn12113(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4677) < 2)
}
func Fn12134(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[595])) = b
	Fn25600(m, 83044280, 1)
	a = m.M
	return
}
func Fn12139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6603) < 6) & base.B2i32(uint32(a+-6607) < 4294967294)
}
func Fn12161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4368)
}
func Fn12164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 462)
}
func Fn12170(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[596]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[596])) = b | 1
	Fn12043(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 496)
}
func Fn12173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-8 == 4360) & base.B2i32(a&4366 != 4364)
}
func Fn12177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2207) < 2)
}
func Fn12179(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3847) < 2)
}
func Fn12199(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if l0 < l1 {
		a = l0
	} else {
		a = l1 + -1
	}
	if l0 < 0 {
		b = 0
	} else {
		b = a
	}
	return b
}
func Fn12205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2263) < 2)
}
func Fn12216(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = l6
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l5
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12218(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var b, c, d, e, f, g float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(b, base.F64_add(base.F64_mul(l1, c), base.F64_mul(l2, d)))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	f = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_add(e, base.F64_add(base.F64_mul(l1, f), base.F64_mul(l2, g)))
	return
}
func Fn12221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a int32
	a = 255
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = a
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l3 & a
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2 & a
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1 & a
	return
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var a int32
	a = 255
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l4 & a
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l3 & a
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2 & a
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1 & a
	return
}
func Fn12224(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	return b<<16&16711680 | c<<24 | d<<8&65280 | e
}
func Fn12247(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if a != 0 {
		b = a
	} else {
		b = l0
	}
	return b
}
func Fn12248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2170)
}
func Fn12294(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[597])) = b
	*(*int32)(unsafe.Add(a, _consts[598])) = b
	Fn25600(m, 83051484, 2)
	a = m.M
	return
}
func Fn12309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2169) < 14)
}
func Fn12319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4609) < 2)
}
func Fn12320(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[599])) = b
	Fn25600(m, 83052588, 1)
	a = m.M
	return
}
func Fn12340(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[600])) = b
	*(*int32)(unsafe.Add(a, _consts[601])) = b
	*(*int32)(unsafe.Add(a, _consts[602])) = b
	Fn25600(m, 83052856, 3)
	a = m.M
	return
}
func Fn12349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2176)
}
func Fn12373(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[603])) = b
	Fn25600(m, 83055228, 1)
	a = m.M
	return
}
func Fn12388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12398(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[604]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[604])) = b | 1
	Fn12307(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12417(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[605])) = b
	*(*int32)(unsafe.Add(a, _consts[606])) = b
	*(*int32)(unsafe.Add(a, _consts[607])) = b
	Fn25600(m, 83056952, 3)
	a = m.M
	return
}
func Fn12437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4360) < 1335) & base.B2i32(uint32(a+-4368) < 4294967290) & base.B2i32(uint32(a+-5693) < 4294965973)
}
func Fn12475(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3061) < 2)
}
func Fn12497(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(c, _consts[608]))
	if a != 0 {
		b = a
	} else {
		b = d
	}
	return b
}
func Fn12513(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[609]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[609])) = b | 1
	Fn12459(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12542(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[610])) = b
	Fn25600(m, 83062044, 1)
	a = m.M
	return
}
func Fn12550(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[611]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[611])) = b | 1
	Fn12547(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12552(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[612])) = b
	*(*int32)(unsafe.Add(a, _consts[613])) = b
	Fn25600(m, 83062612, 2)
	a = m.M
	return
}
func Fn12575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6797) < 2)
}
func Fn12592(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[614])) = b
	Fn25600(m, 83063684, 1)
	a = m.M
	return
}
func Fn12610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l3
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn12620(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0)+24))
	return base.F64_mul(a, float64(-3))
}
func Fn12641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn12650(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0)+24))
	return base.F64_mul(a, float64(-3))
}
func Fn12676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7427) < 2)
}
func Fn12693(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
}
func Fn12701(m *base.Module, l0 int32, l1 int32) float64 {
	c := m.M
	var b int32
	var a float64
	b = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	if b != 0 {
		a = float64(-7)
	} else {
		a = float64(-5)
	}
	return a
}
func Fn12706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7291) < 34)
}
func Fn12713(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[615]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[615])) = b | 1
	Fn12710(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12715(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[616])) = b
	*(*int32)(unsafe.Add(a, _consts[617])) = b
	Fn25600(m, 83068912, 2)
	a = m.M
	return
}
func Fn12721(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[618]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[618])) = b | 1
	Fn12718(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12723(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[619])) = b
	*(*int32)(unsafe.Add(a, _consts[620])) = b
	Fn25600(m, 83069176, 2)
	a = m.M
	return
}
func Fn12732(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[621])) = b
	Fn25600(m, 83069436, 1)
	a = m.M
	return
}
func Fn12744(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[622]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[622])) = b | 1
	Fn12741(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12746(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[623])) = b
	*(*int32)(unsafe.Add(a, _consts[624])) = b
	Fn25600(m, 83069960, 2)
	a = m.M
	return
}
func Fn12752(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[625])) = b
	Fn25600(m, 83070220, 1)
	a = m.M
	return
}
func Fn12758(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[626])) = b
	Fn25600(m, 83070476, 1)
	a = m.M
	return
}
func Fn12764(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[627])) = b
	Fn25600(m, 83070732, 1)
	a = m.M
	return
}
func Fn12775(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[628])) = b
	Fn25600(m, 83071252, 1)
	a = m.M
	return
}
func Fn12781(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[629])) = b
	Fn25600(m, 83071508, 1)
	a = m.M
	return
}
func Fn12787(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[630]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[630])) = b | 1
	Fn12784(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12789(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[631])) = b
	*(*int32)(unsafe.Add(a, _consts[632])) = b
	Fn25600(m, 83071768, 2)
	a = m.M
	return
}
func Fn12795(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[633])) = b
	Fn25600(m, 83072028, 1)
	a = m.M
	return
}
func Fn12801(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[634])) = b
	Fn25600(m, 83072284, 1)
	a = m.M
	return
}
func Fn12815(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[635]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[635])) = b | 1
	Fn12814(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12817(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[636])) = b
	*(*int32)(unsafe.Add(a, _consts[637])) = b
	Fn25600(m, 83072808, 2)
	a = m.M
	return
}
func Fn12822(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[638]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[638])) = b | 1
	Fn12820(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12824(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[639])) = b
	Fn25600(m, 83073068, 1)
	a = m.M
	return
}
func Fn12826(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[640]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[640])) = b | 1
	Fn12825(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12828(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[641])) = b
	*(*int32)(unsafe.Add(a, _consts[642])) = b
	Fn25600(m, 83073324, 2)
	a = m.M
	return
}
func Fn12838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7493) < 36) & base.B2i32(uint32(a+-7527) < 4294967266)
}
func Fn12847(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[643]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[643])) = b | 1
	Fn12845(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn12849(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[644])) = b
	*(*int32)(unsafe.Add(a, _consts[645])) = b
	Fn25600(m, 83074444, 2)
	a = m.M
	return
}
func Fn12864(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[646])) = b
	*(*int32)(unsafe.Add(a, _consts[647])) = b
	Fn25600(m, 83075480, 2)
	a = m.M
	return
}
func Fn12879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2040) < 5183) & base.B2i32(uint32(a+-7221) < 4294962117)
}
func Fn12892(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[648])) = b
	*(*int32)(unsafe.Add(a, _consts[649])) = b
	Fn25600(m, 83077620, 2)
	a = m.M
	return
}
func Fn12946(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[650])) = b
	*(*int32)(unsafe.Add(a, _consts[651])) = b
	*(*int32)(unsafe.Add(a, _consts[652])) = b
	Fn25600(m, 83078632, 3)
	a = m.M
	return
}
func Fn12949(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[653])) = b
	Fn25600(m, 83078656, 1)
	a = m.M
	return
}
func Fn12990(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[654])) = b
	Fn25600(m, 83079796, 1)
	a = m.M
	return
}
func Fn12996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4029) < 3552) & base.B2i32(uint32(a+-4261) < 4294967076) & (base.B2i32(uint32(a+-4849) < 4294966740) & base.B2i32(uint32(a+-7579) < 4294964578))
}
func Fn13083(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[655]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[655])) = b | 1
	Fn13076(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13085(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[656])) = b
	Fn25600(m, 83083776, 1)
	a = m.M
	return
}
func Fn13090(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[657])) = b
	Fn25600(m, 83084036, 1)
	a = m.M
	return
}
func Fn13184(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[658])) = b
	Fn25600(m, 83089780, 1)
	a = m.M
	return
}
func Fn13192(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[659])) = b
	Fn25600(m, 83090364, 1)
	a = m.M
	return
}
func Fn13196(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[660])) = b
	Fn25600(m, 83090376, 1)
	a = m.M
	return
}
func Fn13277(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[661])) = b
	Fn25600(m, 83094036, 1)
	a = m.M
	return
}
func Fn13286(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[662])) = b
	Fn25600(m, 83094628, 1)
	a = m.M
	return
}
func Fn13301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5557) < 972) & base.B2i32(uint32(a+-6527) < 4294966328)
}
func Fn13309(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[663])) = b
	Fn25600(m, 83095784, 1)
	a = m.M
	return
}
func Fn13310(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[664])) = b
	*(*int32)(unsafe.Add(a, _consts[665])) = b
	Fn25600(m, 83095796, 2)
	a = m.M
	return
}
func Fn13347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4030)
}
func Fn13372(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[666]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[666])) = b | 1
	Fn13368(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2449) < 2)
}
func Fn13383(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[667]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[667])) = b | 1
	Fn13382(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13384(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[668])) = b
	Fn25600(m, 83099268, 1)
	a = m.M
	return
}
func Fn13401(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[669]))
	d = *(*int32)(unsafe.Add(a, _consts[670]))
	e = *(*int32)(unsafe.Add(a, _consts[671]))
	f = *(*int32)(unsafe.Add(a, _consts[672]))
	return base.B2i32(l0 == c) | base.B2i32(l0 == d) | base.B2i32(l0 == e) | base.B2i32(l0 == f)
}
func Fn13404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 346)
}
func Fn13409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3737) < 520) & base.B2i32(uint32(a+-4255) < 4294966786)
}
func Fn13426(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, _consts[673]))
	return base.B2i32(b == c)
}
func Fn13433(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[674]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[674])) = b | 1
	Fn13397(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13443(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[673])) = b
	*(*int32)(unsafe.Add(a, _consts[675])) = b
	*(*int32)(unsafe.Add(a, _consts[676])) = b
	Fn25600(m, 83101560, 3)
	a = m.M
	return
}
func Fn13458(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13463(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[677])) = b
	*(*int32)(unsafe.Add(a, _consts[678])) = b
	*(*int32)(unsafe.Add(a, _consts[679])) = b
	Fn25600(m, 83103176, 3)
	a = m.M
	return
}
func Fn13496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4653) < 2)
}
func Fn13518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6229) < 590) & base.B2i32(uint32(a+-6817) < 4294966712)
}
func Fn13523(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[680])) = b
	*(*int32)(unsafe.Add(a, _consts[681])) = b
	*(*int32)(unsafe.Add(a, _consts[682])) = b
	Fn25600(m, 83106960, 3)
	a = m.M
	return
}
func Fn13524(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7109) < 2)
}
func Fn13552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6267) < 2)
}
func Fn13578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6265) < 2)
}
func Fn13589(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13605(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13606(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	return base.F64_add(b, base.F64_mul(c, float64(0.5)))
}
func Fn13607(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	return base.F64_add(b, base.F64_mul(c, float64(0.5)))
}
func Fn13623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	return
}
func Fn13653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4601) < 2)
}
func Fn13662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn13669(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[683]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[683])) = b | 1
	Fn13656(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13671(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[684])) = b
	*(*int32)(unsafe.Add(a, _consts[685])) = b
	*(*int32)(unsafe.Add(a, _consts[686])) = b
	Fn25600(m, 83111524, 3)
	a = m.M
	return
}
func Fn13672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1856) < 72) & base.B2i32(uint32(a+-1926) < 4294967228)
}
func Fn13690(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13691(m *base.Module, l0 int32) {
	b := m.M
	var a int64
	a = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = a
	return
}
func Fn13696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	return
}
func Fn13729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1843) < 206)
}
func Fn13756(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[687])) = b
	Fn25600(m, 83115772, 1)
	a = m.M
	return
}
func Fn13800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13805(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn13810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4366)
}
func Fn13812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4721) < 2)
}
func Fn13815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 498)
}
func Fn13816(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[688])) = b
	*(*int32)(unsafe.Add(a, _consts[689])) = b
	*(*int32)(unsafe.Add(a, _consts[690])) = b
	Fn25600(m, 83117952, 3)
	a = m.M
	return
}
func Fn13839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13853(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[691]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[691])) = b | 1
	Fn13784(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn13859(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn13883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4364)
}
func Fn13892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 4360)
}
func Fn13898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4579) < 2)
}
func Fn13909(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[692])) = b
	Fn25600(m, 83121108, 1)
	a = m.M
	return
}
func Fn13934(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[693])) = b
	Fn25600(m, 83122948, 1)
	a = m.M
	return
}
func Fn13935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3119) < 3430) & base.B2i32(uint32(a+-3805) < 4294966612) & (base.B2i32(uint32(a+-5065) < 4294966038) & base.B2i32(uint32(a+-6541) < 4294965822))
}
func Fn13975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn13986(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[694])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[695])) = b
	Fn25600(m, 83125124, 1)
	a = m.M
	return
}
func Fn14053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6743) < 6) & base.B2i32(uint32(a+-6747) < 4294967294)
}
func Fn14063(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var b, c, d, e float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_mul(l1, b)
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_mul(l1, c)
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_mul(l2, d)
	e = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_mul(l2, e)
	return
}
func Fn14065(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[696])) = b
	*(*int32)(unsafe.Add(a, _consts[697])) = b
	Fn25600(m, 83130924, 2)
	a = m.M
	return
}
func Fn14089(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var b, c, d, e, f, g float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = base.F64_add(b, base.F64_add(base.F64_mul(l1, c), base.F64_mul(l2, d)))
	e = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	f = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = base.F64_add(e, base.F64_add(base.F64_mul(l1, f), base.F64_mul(l2, g)))
	return
}
func Fn14092(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var b, c, d float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	return base.F64_add(b, base.F64_add(base.F64_mul(l1, c), base.F64_mul(l2, d)))
}
func Fn14093(m *base.Module, l0 int32, l1 float64, l2 float64) float64 {
	a := m.M
	var b, c, d float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	c = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	d = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	return base.F64_add(b, base.F64_add(base.F64_mul(l1, c), base.F64_mul(l2, d)))
}
func Fn14095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8285) < 2)
}
func Fn14098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8321) < 2)
}
func Fn14138(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[698])) = b
	Fn25600(m, 83132748, 1)
	a = m.M
	return
}
func Fn14147(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[699])) = b
	*(*int32)(unsafe.Add(a, _consts[700])) = b
	Fn25600(m, 83133516, 2)
	a = m.M
	return
}
func Fn14156(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[701])) = b
	Fn25600(m, 83133780, 1)
	a = m.M
	return
}
func Fn14162(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[702])) = b
	Fn25600(m, 83134036, 1)
	a = m.M
	return
}
func Fn14243(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[703])) = b
	Fn25600(m, 83138272, 1)
	a = m.M
	return
}
func Fn14249(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[704])) = b
	*(*int32)(unsafe.Add(a, _consts[705])) = b
	Fn25600(m, 83138532, 2)
	a = m.M
	return
}
func Fn14397(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[706])) = b
	Fn25600(m, 83144904, 1)
	a = m.M
	return
}
func Fn14438(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[707])) = b
	Fn25600(m, 83146376, 1)
	a = m.M
	return
}
func Fn14444(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[708])) = b
	Fn25600(m, 83146652, 1)
	a = m.M
	return
}
func Fn14455(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[709])) = b
	*(*int32)(unsafe.Add(a, _consts[710])) = b
	Fn25600(m, 83148200, 2)
	a = m.M
	return
}
func Fn14493(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[711])) = b
	*(*int32)(unsafe.Add(a, _consts[712])) = b
	*(*int32)(unsafe.Add(a, _consts[713])) = b
	Fn25600(m, 83149952, 3)
	a = m.M
	return
}
func Fn14507(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[714])) = b
	*(*int32)(unsafe.Add(a, _consts[715])) = b
	Fn25600(m, 83150360, 2)
	a = m.M
	return
}
func Fn14541(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[716])) = b
	Fn25600(m, 83151992, 1)
	a = m.M
	return
}
func Fn14577(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[717])) = b
	Fn25600(m, 83153540, 1)
	a = m.M
	return
}
func Fn14601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2241) < 2)
}
func Fn14617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1515) < 1572) & base.B2i32(uint32(a+-3085) < 4294965728)
}
func Fn14639(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[718])) = b
	Fn25600(m, 83157052, 1)
	a = m.M
	return
}
func Fn14645(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[719])) = b
	Fn25600(m, 83157308, 1)
	a = m.M
	return
}
func Fn14679(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[720])) = b
	Fn25600(m, 83159308, 1)
	a = m.M
	return
}
func Fn14684(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5683) < 958) & base.B2i32(uint32(a+-6639) < 4294966342)
}
func Fn14686(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[721])) = b
	Fn25600(m, 83159892, 1)
	a = m.M
	return
}
func Fn14700(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[722])) = b
	Fn25600(m, 83160916, 1)
	a = m.M
	return
}
func Fn14705(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[723])) = b
	Fn25600(m, 83161172, 1)
	a = m.M
	return
}
func Fn14712(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[724])) = b
	Fn25600(m, 83161428, 1)
	a = m.M
	return
}
func Fn14785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8317) < 2)
}
func Fn14809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6033) < 706) & base.B2i32(uint32(a+-6737) < 4294966594)
}
func Fn14958(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[725])) = b
	Fn25600(m, 83169076, 1)
	a = m.M
	return
}
func Fn14964(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[726])) = b
	Fn25600(m, 83169096, 1)
	a = m.M
	return
}
func Fn14986(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[727]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[727])) = b | 1
	Fn14981(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn14988(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[728])) = b
	Fn25600(m, 83170228, 1)
	a = m.M
	return
}
func Fn14995(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[729]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[729])) = b | 1
	Fn14990(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn14997(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[730])) = b
	*(*int32)(unsafe.Add(a, _consts[731])) = b
	*(*uint8)(unsafe.Add(a, _consts[732])) = uint8(b)
	Fn25600(m, 83170740, 2)
	a = m.M
	return
}
func Fn15010(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[733])) = b
	*(*int32)(unsafe.Add(a, _consts[734])) = b
	Fn25600(m, 83171260, 2)
	a = m.M
	return
}
func Fn15022(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[735])) = b
	Fn25600(m, 83171524, 1)
	a = m.M
	return
}
func Fn15031(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[736])) = b
	*(*int32)(unsafe.Add(a, _consts[737])) = b
	*(*uint8)(unsafe.Add(a, _consts[738])) = uint8(b)
	Fn25600(m, 83172036, 2)
	a = m.M
	return
}
func Fn15062(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[739])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[740])) = b
	Fn25600(m, 83173852, 1)
	a = m.M
	return
}
func Fn15151(m *base.Module, l0 int32) {
	a := m.M
	var c int32
	var b int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	b = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4607182418800017408
	return
}
func Fn15156(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[741]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[741])) = b | 1
	Fn15138(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15158(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[742])) = b
	Fn25600(m, 83178828, 1)
	a = m.M
	return
}
func Fn15175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6523) < 2)
}
func Fn15176(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[743])) = b
	Fn25600(m, 83179604, 1)
	a = m.M
	return
}
func Fn15204(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[744])) = b
	*(*int32)(unsafe.Add(a, _consts[745])) = b
	*(*int32)(unsafe.Add(a, _consts[746])) = b
	Fn25600(m, 83182416, 3)
	a = m.M
	return
}
func Fn15245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8307) < 2)
}
func Fn15250(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[747])) = b
	Fn25600(m, 83185844, 1)
	a = m.M
	return
}
func Fn15254(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[748])) = b
	Fn25600(m, 83185848, 1)
	a = m.M
	return
}
func Fn15260(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[749])) = b
	Fn25600(m, 83186108, 1)
	a = m.M
	return
}
func Fn15267(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[750])) = b
	Fn25600(m, 83186112, 1)
	a = m.M
	return
}
func Fn15271(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[751])) = b
	Fn25600(m, 83186116, 1)
	a = m.M
	return
}
func Fn15275(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[752])) = b
	Fn25600(m, 83186120, 1)
	a = m.M
	return
}
func Fn15279(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[753])) = b
	Fn25600(m, 83186380, 1)
	a = m.M
	return
}
func Fn15286(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[754])) = b
	Fn25600(m, 83186384, 1)
	a = m.M
	return
}
func Fn15287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5971) < 2)
}
func Fn15301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4975) < 2)
}
func Fn15307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6231) < 2)
}
func Fn15314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6233) < 2)
}
func Fn15321(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[755])) = b
	Fn25600(m, 83188308, 1)
	a = m.M
	return
}
func Fn15352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2239) < 2)
}
func Fn15353(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[756])) = b
	Fn25600(m, 83190120, 1)
	a = m.M
	return
}
func Fn15354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1535) < 2)
}
func Fn15419(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[757]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[757])) = b | 1
	Fn15366(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15420(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[758])) = b
	Fn25600(m, 83192916, 1)
	a = m.M
	return
}
func Fn15423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn15440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2191) < 2)
}
func Fn15442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1399) < 3332) & base.B2i32(uint32(a+-4729) < 4294963968)
}
func Fn15451(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[759])) = b
	Fn25600(m, 83194052, 1)
	a = m.M
	return
}
func Fn15459(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[760]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[760])) = b | 1
	Fn15458(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15461(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[761])) = b
	Fn25600(m, 83194924, 1)
	a = m.M
	return
}
func Fn15464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2189) < 1868) & base.B2i32(uint32(a+-4055) < 4294965432)
}
func Fn15513(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var b float64
	b = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(l1, b)
	return
}
func Fn15532(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[762])) = b
	Fn25600(m, 83198964, 1)
	a = m.M
	return
}
func Fn15586(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[763]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[763])) = b | 1
	Fn15563(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15588(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[764])) = b
	*(*int32)(unsafe.Add(a, _consts[765])) = b
	Fn25600(m, 83200328, 2)
	a = m.M
	return
}
func Fn15593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2219) < 12)
}
func Fn15599(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[766])) = b
	Fn25600(m, 83200860, 1)
	a = m.M
	return
}
func Fn15605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1567) < 2)
}
func Fn15606(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[767])) = b
	*(*int32)(unsafe.Add(a, _consts[768])) = b
	*(*int32)(unsafe.Add(a, _consts[769])) = b
	Fn25600(m, 83201644, 3)
	a = m.M
	return
}
func Fn15641(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[770]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[770])) = b | 1
	Fn15623(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn15642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2219) < 2)
}
func Fn15741(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[771])) = b
	Fn25600(m, 83206692, 1)
	a = m.M
	return
}
func Fn15764(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[772])) = b
	Fn25600(m, 83208264, 1)
	a = m.M
	return
}
func Fn15774(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5981) < 228) & base.B2i32(uint32(a+-6187) < 4294967104)
}
func Fn15775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6661) < 398) & base.B2i32(uint32(a+-7057) < 4294966936)
}
func Fn15777(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[773])) = b
	Fn25600(m, 83213796, 1)
	a = m.M
	return
}
func Fn15814(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[774])) = b
	*(*int32)(unsafe.Add(a, _consts[775])) = b
	*(*int32)(unsafe.Add(a, _consts[776])) = b
	Fn25600(m, 83214880, 3)
	a = m.M
	return
}
func Fn15825(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[777])) = b
	Fn25600(m, 83215412, 1)
	a = m.M
	return
}
func Fn15921(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return b*47 + c
}
func Fn15927(m *base.Module, l0 int32) float64 {
	return base.F64_mul(base.F64_convert_i32_s(l0), float64(8))
}
func Fn15928(m *base.Module, l0 int32, l1 int32) float64 {
	var a float64
	a = float64(8)
	return base.F64_add(base.F64_mul(base.F64_convert_i32_s(l1), a), a)
}
func Fn15953(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[778])) = b
	*(*uint8)(unsafe.Add(a, _consts[779])) = uint8(b)
	Fn25600(m, 83223028, 1)
	a = m.M
	return
}
func Fn15973(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[780])) = b
	Fn25600(m, 83223064, 1)
	a = m.M
	return
}
func Fn15989(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[781])) = b
	*(*uint8)(unsafe.Add(a, _consts[782])) = uint8(b)
	Fn25600(m, 83223072, 1)
	a = m.M
	return
}
func Fn16001(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[783])) = b
	Fn25600(m, 83223096, 1)
	a = m.M
	return
}
func Fn16027(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn16075(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[784])) = b
	Fn25600(m, 83224212, 1)
	a = m.M
	return
}
func Fn16103(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn16120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7499) < 2)
}
func Fn16163(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[785]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[785])) = b | 1
	Fn16080(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16165(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[786])) = b
	*(*int32)(unsafe.Add(a, _consts[787])) = b
	Fn25600(m, 83227596, 2)
	a = m.M
	return
}
func Fn16185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7603) < 2)
}
func Fn16200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7533) < 2)
}
func Fn16202(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn16205(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, d, b int64
	c = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c - l1
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	b = d - l1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	return base.B2i32(-1 < b)
}
func Fn16231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-7189) < 2)
}
func Fn16305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 7088)
}
func Fn16338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2193) < 2)
}
func Fn16346(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[788])) = b
	*(*int32)(unsafe.Add(a, _consts[789])) = b
	*(*uint16)(unsafe.Add(a, _consts[790])) = uint16(b)
	Fn25600(m, 83235520, 2)
	a = m.M
	return
}
func Fn16362(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[791]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[791])) = b | 1
	Fn16340(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16379(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[792]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[792])) = b | 1
	Fn16368(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16382(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-3687) < 18) & base.B2i32(uint32(a+-3691) < uint32(b)) & (base.B2i32(uint32(a+-3695) < uint32(b)) & base.B2i32(uint32(a+-3703) < 4294967290))
}
func Fn16384(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	b = -2
	return base.B2i32(uint32(a+-3685) < 18) & base.B2i32(uint32(a+-3689) < uint32(b)) & (base.B2i32(uint32(a+-3693) < uint32(b)) & base.B2i32(uint32(a+-3697) < uint32(b)))
}
func Fn16389(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[793])) = b
	Fn25600(m, 83239428, 1)
	a = m.M
	return
}
func Fn16460(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[794])) = b
	Fn25600(m, 83242588, 1)
	a = m.M
	return
}
func Fn16463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4944) < 21) & base.B2i32(uint32(a+-4958) < 4294967288) & base.B2i32(uint32(a+-4963) < 4294967293)
}
func Fn16465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4944) < 21) & base.B2i32(uint32(a+-4963) < 4294967285)
}
func Fn16489(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[795]))
	d = *(*int32)(unsafe.Add(a, _consts[796]))
	return base.B2i32(l0 == c) | base.B2i32(l0 == d)
}
func Fn16500(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, _consts[797]))
	return base.B2i32(b == c)
}
func Fn16501(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[798]))
	e = *(*int32)(unsafe.Add(a, _consts[799]))
	return base.B2i32(b == d) | base.B2i32(b == e)
}
func Fn16502(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, _consts[798]))
	return base.B2i32(b == c)
}
func Fn16515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 != b {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		return base.B2i32(l1 == c)
	}
	return 1
}
func Fn16516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b != l1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		return base.B2i32(c == l1)
	}
	return 0
}
func Fn16532(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[800]))
	d = *(*int32)(unsafe.Add(a, _consts[801]))
	return base.B2i32(l0 == c) | base.B2i32(l0 == d)
}
func Fn16533(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[802]))
	d = *(*int32)(unsafe.Add(a, _consts[803]))
	return base.B2i32(l0 == c) | base.B2i32(l0 == d)
}
func Fn16541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6483) < 2)
}
func Fn16542(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[804])) = b
	Fn25600(m, 83245640, 1)
	a = m.M
	return
}
func Fn16551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != l1 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return base.B2i32(c == l1)
	}
	return 1
}
func Fn16564(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, _consts[805]))
	if l0 == d {
		b = 89443436
	} else {
		b = 89443304
	}
	e = *(*int32)(unsafe.Add(a, _consts[806]))
	if l0 == e {
		c = 89443440
	} else {
		c = b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	return f
}
func Fn16623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1436)
}
func Fn16626(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[807]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[807])) = b | 1
	Fn16625(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16628(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[808])) = b
	Fn25600(m, 83248852, 1)
	a = m.M
	return
}
func Fn16675(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[809])) = b
	Fn25600(m, 83253724, 1)
	a = m.M
	return
}
func Fn16696(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[810])) = b
	Fn25600(m, 83253728, 1)
	a = m.M
	return
}
func Fn16701(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[811])) = b
	Fn25600(m, 83253732, 1)
	a = m.M
	return
}
func Fn16706(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[812])) = b
	Fn25600(m, 83253736, 1)
	a = m.M
	return
}
func Fn16711(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[813])) = b
	Fn25600(m, 83253740, 1)
	a = m.M
	return
}
func Fn16716(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[814])) = b
	Fn25600(m, 83253744, 1)
	a = m.M
	return
}
func Fn16721(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[815])) = b
	Fn25600(m, 83253748, 1)
	a = m.M
	return
}
func Fn16726(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[816])) = b
	Fn25600(m, 83253752, 1)
	a = m.M
	return
}
func Fn16731(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[817])) = b
	Fn25600(m, 83253756, 1)
	a = m.M
	return
}
func Fn16736(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[818])) = b
	Fn25600(m, 83253760, 1)
	a = m.M
	return
}
func Fn16741(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[819])) = b
	Fn25600(m, 83253764, 1)
	a = m.M
	return
}
func Fn16746(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[820])) = b
	Fn25600(m, 83253768, 1)
	a = m.M
	return
}
func Fn16751(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[821])) = b
	Fn25600(m, 83253772, 1)
	a = m.M
	return
}
func Fn16764(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[822])) = b
	Fn25600(m, 83254284, 1)
	a = m.M
	return
}
func Fn16766(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[823])) = b
	Fn25600(m, 83254288, 1)
	a = m.M
	return
}
func Fn16774(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[824])) = b
	Fn25600(m, 83254548, 1)
	a = m.M
	return
}
func Fn16780(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[825]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[825])) = b | 1
	Fn16776(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16782(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[826])) = b
	*(*int32)(unsafe.Add(a, _consts[827])) = b
	Fn25600(m, 83254804, 2)
	a = m.M
	return
}
func Fn16789(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[828])) = b
	Fn25600(m, 83255068, 1)
	a = m.M
	return
}
func Fn16797(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[829])) = b
	*(*int32)(unsafe.Add(a, _consts[830])) = b
	Fn25600(m, 83255580, 2)
	a = m.M
	return
}
func Fn16804(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[831])) = b
	Fn25600(m, 83255844, 1)
	a = m.M
	return
}
func Fn16809(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[832]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[832])) = b | 1
	Fn16807(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16811(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[833])) = b
	Fn25600(m, 83256100, 1)
	a = m.M
	return
}
func Fn16818(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[834])) = b
	Fn25600(m, 83256356, 1)
	a = m.M
	return
}
func Fn16825(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[835])) = b
	Fn25600(m, 83256612, 1)
	a = m.M
	return
}
func Fn16833(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[836])) = b
	Fn25600(m, 83256868, 1)
	a = m.M
	return
}
func Fn16844(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[837]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[837])) = b | 1
	Fn16842(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16846(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[838])) = b
	Fn25600(m, 83257380, 1)
	a = m.M
	return
}
func Fn16850(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[839]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[839])) = b | 1
	Fn16848(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16852(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[840])) = b
	Fn25600(m, 83257636, 1)
	a = m.M
	return
}
func Fn16856(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[841]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[841])) = b | 1
	Fn16854(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16858(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[842])) = b
	Fn25600(m, 83257892, 1)
	a = m.M
	return
}
func Fn16863(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[843])) = b
	Fn25600(m, 83258148, 1)
	a = m.M
	return
}
func Fn16870(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[844])) = b
	*(*int32)(unsafe.Add(a, _consts[845])) = b
	Fn25600(m, 83258660, 2)
	a = m.M
	return
}
func Fn16880(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[846])) = b
	*(*int32)(unsafe.Add(a, _consts[847])) = b
	Fn25600(m, 83258924, 2)
	a = m.M
	return
}
func Fn16887(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[848])) = b
	Fn25600(m, 83259188, 1)
	a = m.M
	return
}
func Fn16898(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[849])) = b
	Fn25600(m, 83259444, 1)
	a = m.M
	return
}
func Fn16903(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[850]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[850])) = b | 1
	Fn16901(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn16905(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[851])) = b
	*(*int32)(unsafe.Add(a, _consts[852])) = b
	Fn25600(m, 83259700, 2)
	a = m.M
	return
}
func Fn16912(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[853])) = b
	Fn25600(m, 83259964, 1)
	a = m.M
	return
}
func Fn16946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6219) < 6) & base.B2i32(uint32(a+-6223) < 4294967294)
}
func Fn16995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, _consts[854]))
	return base.B2i32(b == c)
}
func Fn17321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8207) < 2)
}
func Fn17366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn17476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8205) < 2)
}
func Fn17532(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[855]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[855])) = b | 1
	Fn17531(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn17562(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, _consts[856]))
	return base.B2i32(b == c)
}
func Fn17577(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[857])) = b
	*(*int32)(unsafe.Add(a, _consts[858])) = b
	*(*int32)(unsafe.Add(a, _consts[859])) = b
	Fn25600(m, 83277616, 3)
	a = m.M
	return
}
func Fn17594(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[860]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[860])) = b | 1
	Fn16795(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn17606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4286) < 2739) & base.B2i32(uint32(a+-7023) < 4294964561)
}
func Fn17617(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[861]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[861])) = b | 1
	Fn17616(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn17619(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[862])) = b
	Fn25600(m, 83280952, 1)
	a = m.M
	return
}
func Fn17626(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[863])) = b
	*(*int32)(unsafe.Add(a, _consts[864])) = b
	*(*int32)(unsafe.Add(a, _consts[865])) = b
	Fn25600(m, 83281488, 3)
	a = m.M
	return
}
func Fn17660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3667) < 2)
}
func Fn17744(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[866]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[866])) = b | 1
	Fn17646(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn17751(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[867])) = b
	Fn25600(m, 83284816, 1)
	a = m.M
	return
}
func Fn17755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn17799(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4617315517961601024
	return
}
func Fn17801(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[868])) = b
	Fn25600(m, 83286372, 1)
	a = m.M
	return
}
func Fn17812(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[869]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[869])) = b | 1
	Fn17803(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, _consts[870]))
	if l1 != b {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[871]))
		e = *(*int32)(unsafe.Add(a, _consts[872]))
		return base.B2i32(l1 == d) | base.B2i32(l1 == e)
	}
	return 1
}
func Fn18054(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[873])) = b
	Fn25600(m, 83296272, 1)
	a = m.M
	return
}
func Fn18055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, _consts[870]))
	if l1 != b {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[871]))
		e = *(*int32)(unsafe.Add(a, _consts[872]))
		return base.B2i32(l1 == d) | base.B2i32(l1 == e)
	}
	return 1
}
func Fn18066(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[874])) = b
	Fn25600(m, 83296276, 1)
	a = m.M
	return
}
func Fn18067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, _consts[870]))
	if l1 != b {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[871]))
		e = *(*int32)(unsafe.Add(a, _consts[872]))
		return base.B2i32(l1 == d) | base.B2i32(l1 == e)
	}
	return 1
}
func Fn18083(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[875])) = b
	Fn25600(m, 83296280, 1)
	a = m.M
	return
}
func Fn18084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, _consts[870]))
	if l1 != b {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[871]))
		e = *(*int32)(unsafe.Add(a, _consts[872]))
		return base.B2i32(l1 == d) | base.B2i32(l1 == e)
	}
	return 1
}
func Fn18092(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[876])) = b
	Fn25600(m, 83296284, 1)
	a = m.M
	return
}
func Fn18093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = c
	b = *(*int32)(unsafe.Add(a, _consts[870]))
	if l1 != b {
		c = 0
		d = *(*int32)(unsafe.Add(a, _consts[871]))
		e = *(*int32)(unsafe.Add(a, _consts[872]))
		return base.B2i32(l1 == d) | base.B2i32(l1 == e)
	}
	return 1
}
func Fn18098(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[877])) = b
	Fn25600(m, 83296288, 1)
	a = m.M
	return
}
func Fn18103(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[878]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[878])) = b | 1
	Fn18101(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18105(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[879])) = b
	*(*int32)(unsafe.Add(a, _consts[880])) = b
	Fn25600(m, 83296548, 2)
	a = m.M
	return
}
func Fn18146(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[881]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[881])) = b | 1
	Fn18073(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18148(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[882])) = b
	*(*int32)(unsafe.Add(a, _consts[883])) = b
	Fn25600(m, 83297352, 2)
	a = m.M
	return
}
func Fn18151(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[884]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[884])) = b | 1
	Fn18150(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18153(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[885])) = b
	*(*int32)(unsafe.Add(a, _consts[886])) = b
	Fn25600(m, 83297616, 2)
	a = m.M
	return
}
func Fn18157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4415) < 2)
}
func Fn18180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3637) < 2)
}
func Fn18181(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[887])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[888])) = b
	Fn25600(m, 83298396, 1)
	a = m.M
	return
}
func Fn18182(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[889])) = b
	*(*int32)(unsafe.Add(a, _consts[890])) = b
	*(*int32)(unsafe.Add(a, _consts[891])) = b
	Fn25600(m, 83298408, 3)
	a = m.M
	return
}
func Fn18195(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[892])) = b
	*(*int32)(unsafe.Add(a, _consts[893])) = b
	Fn25600(m, 83299192, 2)
	a = m.M
	return
}
func Fn18199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3665) < 2870) & base.B2i32(uint32(a+-6533) < 4294964430)
}
func Fn18201(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = a
	return a
}
func Fn18208(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[894])) = b
	*(*int32)(unsafe.Add(a, _consts[895])) = b
	*(*int32)(unsafe.Add(a, _consts[896])) = b
	Fn25600(m, 83299788, 3)
	a = m.M
	return
}
func Fn18216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return
}
func Fn18221(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[897])) = b
	Fn25600(m, 83301084, 1)
	a = m.M
	return
}
func Fn18224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3119) < 3430) & base.B2i32(uint32(a+-6541) < 4294963876)
}
func Fn18226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-3119) < 3430) & base.B2i32(uint32(a+-3805) < 4294966612) & (base.B2i32(uint32(a+-5065) < 4294966038) & base.B2i32(uint32(a+-6541) < 4294965822))
}
func Fn18247(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[898])) = b
	*(*int32)(unsafe.Add(a, _consts[899])) = b
	Fn25600(m, 83302812, 2)
	a = m.M
	return
}
func Fn18250(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[900])) = b
	*(*int32)(unsafe.Add(a, _consts[901])) = b
	*(*int32)(unsafe.Add(a, _consts[902])) = b
	Fn25600(m, 83303088, 3)
	a = m.M
	return
}
func Fn18259(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[903]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[903])) = b | 1
	Fn17669(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4563) < 2336) & base.B2i32(uint32(a+-6893) < 4294964968)
}
func Fn18281(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[904])) = b
	Fn25600(m, 83305328, 1)
	a = m.M
	return
}
func Fn18290(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = a
	return a
}
func Fn18295(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[905])) = b
	Fn25600(m, 83306128, 1)
	a = m.M
	return
}
func Fn18306(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[906])) = b
	*(*int32)(unsafe.Add(a, _consts[907])) = b
	Fn25600(m, 83307412, 2)
	a = m.M
	return
}
func Fn18312(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[908]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[908])) = b | 1
	Fn17679(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn18315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18324(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[909])) = b
	*(*int32)(unsafe.Add(a, _consts[910])) = b
	*(*int32)(unsafe.Add(a, _consts[911])) = b
	Fn25600(m, 83308640, 3)
	a = m.M
	return
}
func Fn18343(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[912])) = b
	Fn25600(m, 83309408, 1)
	a = m.M
	return
}
func Fn18345(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[913])) = b
	Fn25600(m, 83309412, 1)
	a = m.M
	return
}
func Fn18375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6896)
}
func Fn18391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4563) < 2)
}
func Fn18402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 6894)
}
func Fn18403(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[914])) = b
	Fn25600(m, 83310468, 1)
	a = m.M
	return
}
func Fn18412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1950) < 76)
}
func Fn18420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6311) < 2)
}
func Fn18422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6817) < 2)
}
func Fn18426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6309) < 2)
}
func Fn18477(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if e != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			a = base.B2i32(f != 0)
		}
	}
	return a
}
func Fn18524(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[915])) = b
	*(*int32)(unsafe.Add(a, _consts[916])) = b
	*(*int32)(unsafe.Add(a, _consts[917])) = b
	Fn25600(m, 83315988, 3)
	a = m.M
	return
}
func Fn18536(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[918])) = b
	*(*int32)(unsafe.Add(a, _consts[919])) = b
	*(*int32)(unsafe.Add(a, _consts[920])) = b
	Fn25600(m, 83316600, 3)
	a = m.M
	return
}
func Fn18539(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[921])) = b
	*(*int32)(unsafe.Add(a, _consts[922])) = b
	*(*int32)(unsafe.Add(a, _consts[923])) = b
	Fn25600(m, 83316880, 3)
	a = m.M
	return
}
func Fn18607(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = l4
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18612(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[924])) = b
	Fn25600(m, 83320428, 1)
	a = m.M
	return
}
func Fn18614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 632)
}
func Fn18631(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[925])) = b
	Fn25600(m, 83322232, 1)
	a = m.M
	return
}
func Fn18734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	return
}
func Fn18760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l2
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn18932(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[926])) = b
	Fn25600(m, 83338344, 1)
	a = m.M
	return
}
func Fn18939(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[927])) = b
	Fn25600(m, 83338864, 1)
	a = m.M
	return
}
func Fn18961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1979) < 2)
}
func Fn19019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return
}
func Fn19028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1951) < 2)
}
func Fn19049(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[928])) = b
	*(*int32)(unsafe.Add(a, _consts[929])) = b
	Fn25600(m, 83342092, 2)
	a = m.M
	return
}
func Fn19055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 1964)
}
func Fn19078(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[930])) = b
	Fn25600(m, 83342896, 1)
	a = m.M
	return
}
func Fn19093(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[931])) = b
	Fn25600(m, 83343432, 1)
	a = m.M
	return
}
func Fn19200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1403) < 2)
}
func Fn19202(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[932])) = b
	Fn25600(m, 83347796, 1)
	a = m.M
	return
}
func Fn19206(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if c != 0 {
	} else {
		d = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(d)
		b = 0
		e = *(*int32)(unsafe.Add(a, _consts[933]))
		Fn88(m, e)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[934])) = b
		*(*int32)(unsafe.Add(a, _consts[933])) = b
	}
	return
}
func Fn19237(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[935]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[935])) = b | 1
	Fn19235(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn19239(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[936])) = b
	Fn25600(m, 83350872, 1)
	a = m.M
	return
}
func Fn19250(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	Fn25060(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
a:
	return
b:
	return
}
func Fn19269(m *base.Module) {
	a := m.M
	*(*int64)(unsafe.Add(a, _consts[937])) = 0
	return
}
func Fn19276(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[938]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[938])) = b | 1
	Fn19273(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn19278(m *base.Module) {
	a := m.M
	var c int32
	var b int64
	c = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[939])) = b
	*(*int64)(unsafe.Add(a, _consts[940])) = b
	*(*int32)(unsafe.Add(a, _consts[941])) = c
	Fn25600(m, 83353180, 1)
	a = m.M
	return
}
func Fn19281(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[942]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[942])) = b | 1
	Fn18917(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn19302(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[943])) = b
	*(*int32)(unsafe.Add(a, _consts[944])) = b
	Fn25600(m, 83353468, 2)
	a = m.M
	return
}
func Fn19322(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[945]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[945])) = b | 1
	Fn19198(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn19330(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[946])) = b
	Fn25600(m, 83354348, 1)
	a = m.M
	return
}
func Fn19339(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[947]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[947])) = b | 1
	Fn19297(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn19359(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn19361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-857) < 2)
}
func Fn19362(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[948])) = b
	*(*int32)(unsafe.Add(a, _consts[949])) = b
	Fn25600(m, 83356312, 2)
	a = m.M
	return
}
func Fn19385(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[950])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[951])) = b
	Fn25600(m, 83356576, 1)
	a = m.M
	return
}
func Fn19408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-203) < 2)
}
func Fn19456(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[952])) = b
	Fn25600(m, 83362848, 1)
	a = m.M
	return
}
func Fn19488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1573) < 212) & base.B2i32(uint32(a+-1783) < 4294967232)
}
func Fn19530(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[953])) = b
	*(*int32)(unsafe.Add(a, _consts[954])) = b
	Fn25600(m, 83366388, 2)
	a = m.M
	return
}
func Fn19585(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[955])) = b
	Fn25600(m, 83373660, 1)
	a = m.M
	return
}
func Fn19669(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[956])) = b
	Fn25600(m, 83378308, 1)
	a = m.M
	return
}
func Fn19714(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[957])) = b
	*(*int32)(unsafe.Add(a, _consts[958])) = b
	*(*uint8)(unsafe.Add(a, _consts[959])) = uint8(b)
	Fn25600(m, 83380664, 2)
	a = m.M
	return
}
func Fn19807(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[960])) = b
	*(*int32)(unsafe.Add(a, _consts[961])) = b
	*(*int32)(unsafe.Add(a, _consts[962])) = b
	Fn25600(m, 83386048, 3)
	a = m.M
	return
}
func Fn19814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1539) < 5812) & base.B2i32(uint32(a+-7349) < 4294961488)
}
func Fn19826(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[963])) = b
	Fn25600(m, 83386676, 1)
	a = m.M
	return
}
func Fn19831(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[964])) = b
	Fn25600(m, 83386680, 1)
	a = m.M
	return
}
func Fn19836(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[965])) = b
	Fn25600(m, 83386684, 1)
	a = m.M
	return
}
func Fn19841(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[966])) = b
	Fn25600(m, 83386688, 1)
	a = m.M
	return
}
func Fn19846(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[967])) = b
	Fn25600(m, 83386692, 1)
	a = m.M
	return
}
func Fn19851(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[968])) = b
	Fn25600(m, 83386696, 1)
	a = m.M
	return
}
func Fn19856(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[969])) = b
	Fn25600(m, 83386700, 1)
	a = m.M
	return
}
func Fn19861(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[970])) = b
	Fn25600(m, 83386704, 1)
	a = m.M
	return
}
func Fn19866(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[971])) = b
	*(*int32)(unsafe.Add(a, _consts[972])) = b
	Fn25600(m, 83386708, 2)
	a = m.M
	return
}
func Fn19871(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[973])) = b
	Fn25600(m, 83386716, 1)
	a = m.M
	return
}
func Fn19876(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[974])) = b
	Fn25600(m, 83386720, 1)
	a = m.M
	return
}
func Fn19881(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[975])) = b
	Fn25600(m, 83386724, 1)
	a = m.M
	return
}
func Fn19886(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[976])) = b
	Fn25600(m, 83386728, 1)
	a = m.M
	return
}
func Fn19891(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[977])) = b
	Fn25600(m, 83386732, 1)
	a = m.M
	return
}
func Fn19896(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[978])) = b
	Fn25600(m, 83386736, 1)
	a = m.M
	return
}
func Fn19901(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[979])) = b
	Fn25600(m, 83386740, 1)
	a = m.M
	return
}
func Fn19906(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[980])) = b
	Fn25600(m, 83386744, 1)
	a = m.M
	return
}
func Fn19918(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[981])) = b
	Fn25600(m, 83387260, 1)
	a = m.M
	return
}
func Fn19925(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1775) < 2)
}
func Fn19928(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[982])) = b
	Fn25600(m, 83387772, 1)
	a = m.M
	return
}
func Fn19936(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[983])) = b
	Fn25600(m, 83388028, 1)
	a = m.M
	return
}
func Fn19943(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[984])) = b
	Fn25600(m, 83388284, 1)
	a = m.M
	return
}
func Fn19951(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[985])) = b
	Fn25600(m, 83388540, 1)
	a = m.M
	return
}
func Fn19958(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[986])) = b
	Fn25600(m, 83388796, 1)
	a = m.M
	return
}
func Fn19965(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[987])) = b
	Fn25600(m, 83389052, 1)
	a = m.M
	return
}
func Fn19972(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[988])) = b
	Fn25600(m, 83389308, 1)
	a = m.M
	return
}
func Fn19980(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[989])) = b
	Fn25600(m, 83389564, 1)
	a = m.M
	return
}
func Fn19988(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[990])) = b
	Fn25600(m, 83389820, 1)
	a = m.M
	return
}
func Fn19995(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[991])) = b
	Fn25600(m, 83390076, 1)
	a = m.M
	return
}
func Fn20002(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[992])) = b
	Fn25600(m, 83390332, 1)
	a = m.M
	return
}
func Fn20012(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[993])) = b
	Fn25600(m, 83390588, 1)
	a = m.M
	return
}
func Fn20019(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[994])) = b
	Fn25600(m, 83390844, 1)
	a = m.M
	return
}
func Fn20026(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[995])) = b
	Fn25600(m, 83391100, 1)
	a = m.M
	return
}
func Fn20034(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[996])) = b
	Fn25600(m, 83391356, 1)
	a = m.M
	return
}
func Fn20041(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[997])) = b
	Fn25600(m, 83391612, 1)
	a = m.M
	return
}
func Fn20048(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[998])) = b
	Fn25600(m, 83391868, 1)
	a = m.M
	return
}
func Fn20055(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[999])) = b
	Fn25600(m, 83392124, 1)
	a = m.M
	return
}
func Fn20062(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[1000])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[1001])) = b
	Fn25600(m, 83392380, 1)
	a = m.M
	return
}
func Fn20069(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1002])) = b
	Fn25600(m, 83392636, 1)
	a = m.M
	return
}
func Fn20076(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1003])) = b
	Fn25600(m, 83392892, 1)
	a = m.M
	return
}
func Fn20086(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1004])) = b
	Fn25600(m, 83393148, 1)
	a = m.M
	return
}
func Fn20094(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1005])) = b
	Fn25600(m, 83393404, 1)
	a = m.M
	return
}
func Fn20101(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1006])) = b
	Fn25600(m, 83393660, 1)
	a = m.M
	return
}
func Fn20108(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1007])) = b
	Fn25600(m, 83393916, 1)
	a = m.M
	return
}
func Fn20115(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1008])) = b
	Fn25600(m, 83394172, 1)
	a = m.M
	return
}
func Fn20122(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1009])) = b
	Fn25600(m, 83394428, 1)
	a = m.M
	return
}
func Fn20129(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1010])) = b
	Fn25600(m, 83394684, 1)
	a = m.M
	return
}
func Fn20136(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1011])) = b
	Fn25600(m, 83394940, 1)
	a = m.M
	return
}
func Fn20143(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1012])) = b
	Fn25600(m, 83395196, 1)
	a = m.M
	return
}
func Fn20150(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1013])) = b
	Fn25600(m, 83395452, 1)
	a = m.M
	return
}
func Fn20157(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1014])) = b
	Fn25600(m, 83395708, 1)
	a = m.M
	return
}
func Fn20164(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1015])) = b
	Fn25600(m, 83395964, 1)
	a = m.M
	return
}
func Fn20171(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1016])) = b
	Fn25600(m, 83396220, 1)
	a = m.M
	return
}
func Fn20178(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1017])) = b
	Fn25600(m, 83396476, 1)
	a = m.M
	return
}
func Fn20185(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1018])) = b
	Fn25600(m, 83396732, 1)
	a = m.M
	return
}
func Fn20193(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1019])) = b
	*(*int32)(unsafe.Add(a, _consts[1020])) = b
	*(*uint8)(unsafe.Add(a, _consts[1021])) = uint8(b)
	Fn25600(m, 83396988, 2)
	a = m.M
	return
}
func Fn20200(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1022])) = b
	Fn25600(m, 83397252, 1)
	a = m.M
	return
}
func Fn20207(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1023])) = b
	Fn25600(m, 83397508, 1)
	a = m.M
	return
}
func Fn20214(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1024])) = b
	Fn25600(m, 83397764, 1)
	a = m.M
	return
}
func Fn20221(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1025])) = b
	Fn25600(m, 83398020, 1)
	a = m.M
	return
}
func Fn20228(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1026])) = b
	Fn25600(m, 83398276, 1)
	a = m.M
	return
}
func Fn20229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1573) < 144)
}
func Fn20237(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1027])) = b
	Fn25600(m, 83398532, 1)
	a = m.M
	return
}
func Fn20244(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1028])) = b
	Fn25600(m, 83398788, 1)
	a = m.M
	return
}
func Fn20251(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1029])) = b
	Fn25600(m, 83399044, 1)
	a = m.M
	return
}
func Fn20258(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1030])) = b
	Fn25600(m, 83399300, 1)
	a = m.M
	return
}
func Fn20265(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1031])) = b
	Fn25600(m, 83399556, 1)
	a = m.M
	return
}
func Fn20272(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1032])) = b
	Fn25600(m, 83399812, 1)
	a = m.M
	return
}
func Fn20279(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1033])) = b
	Fn25600(m, 83400068, 1)
	a = m.M
	return
}
func Fn20286(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1034])) = b
	Fn25600(m, 83400324, 1)
	a = m.M
	return
}
func Fn20293(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1035])) = b
	Fn25600(m, 83400580, 1)
	a = m.M
	return
}
func Fn20300(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1036])) = b
	Fn25600(m, 83400836, 1)
	a = m.M
	return
}
func Fn20307(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1037])) = b
	Fn25600(m, 83401092, 1)
	a = m.M
	return
}
func Fn20314(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1038])) = b
	Fn25600(m, 83401348, 1)
	a = m.M
	return
}
func Fn20337(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1039])) = b
	Fn25600(m, 83402708, 1)
	a = m.M
	return
}
func Fn20397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn20422(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1040])) = b
	Fn25600(m, 83408012, 1)
	a = m.M
	return
}
func Fn20423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn20488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d int32
	b = l1
	c = l2
	d = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
	return
}
func Fn20492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	return
}
func Fn20712(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1041])) = b
	Fn25600(m, 83428220, 1)
	a = m.M
	return
}
func Fn20722(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1042])) = b
	Fn25600(m, 83428224, 1)
	a = m.M
	return
}
func Fn20727(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1043])) = b
	Fn25600(m, 83428228, 1)
	a = m.M
	return
}
func Fn20732(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1044])) = b
	Fn25600(m, 83428232, 1)
	a = m.M
	return
}
func Fn20753(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1045])) = b
	Fn25600(m, 83428492, 1)
	a = m.M
	return
}
func Fn20782(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1046])) = b
	Fn25600(m, 83428748, 1)
	a = m.M
	return
}
func Fn20787(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1047])) = b
	Fn25600(m, 83428752, 1)
	a = m.M
	return
}
func Fn20792(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1048])) = b
	Fn25600(m, 83428756, 1)
	a = m.M
	return
}
func Fn20797(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1049])) = b
	Fn25600(m, 83428760, 1)
	a = m.M
	return
}
func Fn20808(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1050])) = b
	*(*int32)(unsafe.Add(a, _consts[1051])) = b
	Fn25600(m, 83429020, 2)
	a = m.M
	return
}
func Fn20829(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1052])) = b
	Fn25600(m, 83429036, 1)
	a = m.M
	return
}
func Fn20841(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1053])) = b
	Fn25600(m, 83429048, 1)
	a = m.M
	return
}
func Fn20854(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1054])) = b
	Fn25600(m, 83429052, 1)
	a = m.M
	return
}
func Fn20977(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1055]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1055])) = b | 1
	Fn20976(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn20988(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1056])) = b
	Fn25600(m, 83433280, 1)
	a = m.M
	return
}
func Fn20997(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1057]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1057])) = b | 1
	Fn20992(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21002(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1058])) = b
	*(*int32)(unsafe.Add(a, _consts[1059])) = b
	*(*int32)(unsafe.Add(a, _consts[1060])) = b
	Fn25600(m, 83433848, 3)
	a = m.M
	return
}
func Fn21009(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1061])) = b
	*(*int32)(unsafe.Add(a, _consts[1062])) = b
	*(*int32)(unsafe.Add(a, _consts[1063])) = b
	Fn25600(m, 83434116, 3)
	a = m.M
	return
}
func Fn21011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn21033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = base.I32_div_s(l0-e, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn21067(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1064])) = b
	*(*int32)(unsafe.Add(a, _consts[1065])) = b
	Fn25600(m, 83436308, 2)
	a = m.M
	return
}
func Fn21076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1513) < 2)
}
func Fn21085(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[1066])) = 0
	*(*uint8)(unsafe.Add(a, _consts[1067])) = uint8(b)
	return
}
func Fn21086(m *base.Module, l0 int32) int32 {
	var a int32
	a = l0 >> 31
	return l0 ^ a - a
}
func Fn21087(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var b, c, a, d, e, f float64
	if base.F64_ne(l0, l0) != 0 {
		c = l0
		goto c
	}
	if base.F64_ne(base.F64_div(float64(1), l0), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto a
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto a
	}
	a = l1
e:
	if base.F64_ne(a, a) != 0 {
		e = a
		goto d
	}
	if base.F64_ne(base.F64_div(float64(1), a), math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(a, float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto b
	}
	f = l2
f:
	return f
c:
	a = c
	goto e
a:
	if base.F64_ge(l0, l1) != 0 {
		goto g
	}
	b = l1
h:
	c = b
	goto c
g:
	b = l0
	goto h
d:
	f = e
	goto f
b:
	if base.F64_ge(a, l2) != 0 {
		goto i
	}
	d = l2
j:
	e = d
	goto d
i:
	d = a
	goto j
}
func Fn21088(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	var a, b float64
	if base.F64_ge(l1, l2) == 0 {
		if base.F64_lt(l0, l1) != 0 {
			b = l1
		} else {
			if base.F64_gt(l0, l2) != 0 {
				a = l2
			} else {
				a = l0
			}
			b = a
		}
		return b
	}
	return l0
}
func Fn21094(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1068])) = b
	*(*int32)(unsafe.Add(a, _consts[1069])) = b
	Fn25600(m, 83437420, 2)
	a = m.M
	return
}
func Fn21112(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1070])) = b
	Fn25600(m, 83437940, 1)
	a = m.M
	return
}
func Fn21132(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1071]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1071])) = b | 1
	Fn21129(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21134(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1072])) = b
	*(*int32)(unsafe.Add(a, _consts[1073])) = b
	Fn25600(m, 83439028, 2)
	a = m.M
	return
}
func Fn21137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	return
}
func Fn21153(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1074])) = b
	Fn25600(m, 83439896, 1)
	a = m.M
	return
}
func Fn21166(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1075])) = b
	Fn25600(m, 83440840, 1)
	a = m.M
	return
}
func Fn21173(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1076])) = b
	Fn25600(m, 83441212, 1)
	a = m.M
	return
}
func Fn21178(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1077])) = b
	*(*int32)(unsafe.Add(a, _consts[1078])) = b
	Fn25600(m, 83441472, 2)
	a = m.M
	return
}
func Fn21189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1407) < 838) & base.B2i32(uint32(a+-1545) < 4294967248) & base.B2i32(uint32(a+-2243) < 4294966600)
}
func Fn21203(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1079])) = b
	*(*int32)(unsafe.Add(a, _consts[1080])) = b
	Fn25600(m, 83443356, 2)
	a = m.M
	return
}
func Fn21216(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1081])) = b
	*(*int32)(unsafe.Add(a, _consts[1082])) = b
	Fn25600(m, 83443876, 2)
	a = m.M
	return
}
func Fn21228(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1083])) = b
	Fn25600(m, 83444140, 1)
	a = m.M
	return
}
func Fn21235(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1084])) = b
	Fn25600(m, 83444396, 1)
	a = m.M
	return
}
func Fn21245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-1947) < 4890) & base.B2i32(uint32(a+-6835) < 4294962410)
}
func Fn21295(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[1085])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[1086])) = b
	Fn25600(m, 83446556, 1)
	a = m.M
	return
}
func Fn21318(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1087])) = b
	Fn25600(m, 83447400, 1)
	a = m.M
	return
}
func Fn21324(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1088])) = b
	Fn25600(m, 83447668, 1)
	a = m.M
	return
}
func Fn21359(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1089])) = b
	Fn25600(m, 83448960, 1)
	a = m.M
	return
}
func Fn21378(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1090])) = b
	Fn25600(m, 83450328, 1)
	a = m.M
	return
}
func Fn21387(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1091])) = b
	Fn25600(m, 83450932, 1)
	a = m.M
	return
}
func Fn21394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4239) < 308) & base.B2i32(uint32(a+-4543) < 4294966996)
}
func Fn21405(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1092]))
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	return
}
func Fn21433(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1093]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1093])) = b | 1
	Fn21404(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4547) < 190) & base.B2i32(uint32(a+-4735) < 4294967118)
}
func Fn21442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4239) < 308) & base.B2i32(uint32(a+-4543) < 4294966996)
}
func Fn21457(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	*(*float32)(unsafe.Add(a, uint32(l0)+108)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+104)) = l1
	return
}
func Fn21461(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if uint32(l1) < 10 {
		a = l1
	} else {
		a = -1
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+128)) = a
	return
}
func Fn21486(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1094])) = b
	*(*int32)(unsafe.Add(a, _consts[1095])) = b
	Fn25600(m, 83454916, 2)
	a = m.M
	return
}
func Fn21507(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1096]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1096])) = b | 1
	Fn21484(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21508(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1097])) = b
	*(*int32)(unsafe.Add(a, _consts[1098])) = b
	*(*int32)(unsafe.Add(a, _consts[1099])) = b
	Fn25600(m, 83456476, 3)
	a = m.M
	return
}
func Fn21532(m *base.Module, l0 float32) float32 {
	var a, b, c float32
	a = float32(1)
	if base.F32_gt(l0, a) != 0 {
		b = a
	} else {
		b = l0
	}
	if base.F32_lt(l0, float32(0)) != 0 {
		c = float32(0)
	} else {
		c = b
	}
	return c
}
func Fn21535(m *base.Module, l0 int32) int32 {
	var b, a, c, d int32
	b = 0
	if b < l0 {
		a = l0
	} else {
		a = b
	}
	c = 255
	if a < c {
		d = a
	} else {
		d = c
	}
	return d
}
func Fn21542(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1100])) = b
	*(*int32)(unsafe.Add(a, _consts[1101])) = b
	Fn25600(m, 83457868, 2)
	a = m.M
	return
}
func Fn21546(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1102])) = b
	Fn25600(m, 83458136, 1)
	a = m.M
	return
}
func Fn21551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn21569(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1103])) = b
	Fn25600(m, 83459464, 1)
	a = m.M
	return
}
func Fn21582(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if c != 0 {
		a = 612
	} else {
		a = 616
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[61])))
	return d
}
func Fn21584(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1104])) = b
	*(*int32)(unsafe.Add(a, _consts[1105])) = b
	Fn25600(m, 83459980, 2)
	a = m.M
	return
}
func Fn21625(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1106]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1106])) = b | 1
	Fn21585(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21627(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1107])) = b
	Fn25600(m, 83461120, 1)
	a = m.M
	return
}
func Fn21637(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1108]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1108])) = b | 1
	Fn21557(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21652(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1109]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1109])) = b | 1
	Fn21500(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21659(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1110])) = b
	*(*int32)(unsafe.Add(a, _consts[1111])) = b
	Fn25600(m, 83463556, 2)
	a = m.M
	return
}
func Fn21675(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1112])) = b
	Fn25600(m, 83463600, 1)
	a = m.M
	return
}
func Fn21679(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1113]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1113])) = b | 1
	Fn21678(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21681(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1114])) = b
	*(*int32)(unsafe.Add(a, _consts[1115])) = b
	*(*int32)(unsafe.Add(a, _consts[1116])) = b
	Fn25600(m, 83463860, 3)
	a = m.M
	return
}
func Fn21693(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1117])) = b
	*(*int32)(unsafe.Add(a, _consts[1118])) = b
	Fn25600(m, 83464396, 2)
	a = m.M
	return
}
func Fn21714(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1119]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1119])) = b | 1
	Fn21713(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21716(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1120])) = b
	Fn25600(m, 83466268, 1)
	a = m.M
	return
}
func Fn21736(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1121])) = b
	*(*int32)(unsafe.Add(a, _consts[1122])) = b
	Fn25600(m, 83466784, 2)
	a = m.M
	return
}
func Fn21760(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1123])) = b
	*(*int32)(unsafe.Add(a, _consts[1124])) = b
	Fn25600(m, 83467836, 2)
	a = m.M
	return
}
func Fn21761(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3
	b = *(*int32)(unsafe.Add(a, _consts[1125]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	c = *(*int32)(unsafe.Add(a, _consts[1126]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	return
}
func Fn21806(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1127]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1127])) = b | 1
	Fn21773(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21841(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1128])) = b
	*(*int32)(unsafe.Add(a, _consts[1129])) = b
	Fn25600(m, 83471012, 2)
	a = m.M
	return
}
func Fn21846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-4240) < 395) & base.B2i32(uint32(a+-4633) < 4294966905)
}
func Fn21850(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1130])) = b
	Fn25600(m, 83471172, 1)
	a = m.M
	return
}
func Fn21852(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	return
}
func Fn21887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8053) < 146)
}
func Fn21926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8245) < 32)
}
func Fn21932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8250)
}
func Fn21933(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8297) < 2)
}
func Fn21936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8293) < 2)
}
func Fn21939(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	return
}
func Fn21947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8309) < 2)
}
func Fn21950(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	return
}
func Fn21959(m *base.Module, l0 int32) {
	a := m.M
	var b, c float32
	b = *(*float32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	c = *(*float32)(unsafe.Add(a, uint32(l0)+20))
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = base.F32_add(b, c)
	return
}
func Fn21968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8319) < 2)
}
func Fn21971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8258)
}
func Fn21973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8201) < 2)
}
func Fn21986(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1131]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1131])) = b | 1
	Fn21978(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn21988(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1132])) = b
	Fn25600(m, 83477252, 1)
	a = m.M
	return
}
func Fn22019(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1133]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1133])) = b | 1
	Fn21856(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22028(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1134])) = b
	*(*int32)(unsafe.Add(a, _consts[1135])) = b
	*(*int32)(unsafe.Add(a, _consts[1136])) = b
	Fn25600(m, 83479932, 3)
	a = m.M
	return
}
func Fn22042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8303) < 2)
}
func Fn22051(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, _consts[104]))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		e = *(*int32)(unsafe.Add(a, uint32(c+d<<3)+16))
		return base.B2i32(uint32(e+-8058) < 8)
	}
	return 0
}
func Fn22054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b)
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn22057(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, _consts[104]))
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		e = *(*int32)(unsafe.Add(a, uint32(c+d<<3)+16))
		return base.B2i32(base.B2i32(e&-2 == 8054) != 0)
	}
	return 0
}
func Fn22059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8301) < 2)
}
func Fn22061(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294967296
	return
}
func Fn22065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8313) < 2)
}
func Fn22090(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1137])) = b
	Fn25600(m, 83482576, 1)
	a = m.M
	return
}
func Fn22092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8295) < 2)
}
func Fn22093(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	return (b + c) & 127
}
func Fn22097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8196)
}
func Fn22101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8272)
}
func Fn22115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8264) < 6)
}
func Fn22123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8299) < 2)
}
func Fn22124(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1138])) = b
	*(*int32)(unsafe.Add(a, _consts[1139])) = b
	Fn25600(m, 83484928, 2)
	a = m.M
	return
}
func Fn22127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8274)
}
func Fn22131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8325) < 2)
}
func Fn22133(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1140])) = b
	Fn25600(m, 83485208, 1)
	a = m.M
	return
}
func Fn22135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8321) < 2)
}
func Fn22139(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1141]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1141])) = b | 1
	Fn22138(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22141(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1142])) = b
	*(*int32)(unsafe.Add(a, _consts[1143])) = b
	Fn25600(m, 83485804, 2)
	a = m.M
	return
}
func Fn22152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8256)
}
func Fn22190(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1144]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1144])) = b | 1
	Fn22184(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22192(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1145])) = b
	Fn25600(m, 83488384, 1)
	a = m.M
	return
}
func Fn22209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8311) < 2)
}
func Fn22223(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1146])) = b
	Fn25600(m, 83489544, 1)
	a = m.M
	return
}
func Fn22227(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1147]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1147])) = b | 1
	Fn22188(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8267) < 2)
}
func Fn22264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8253) < 2)
}
func Fn22268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8262)
}
func Fn22284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8243) < 2)
}
func Fn22565(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	return b + (c ^ -1)
}
func Fn22588(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1148])) = b
	*(*int32)(unsafe.Add(a, _consts[1149])) = b
	*(*int32)(unsafe.Add(a, _consts[1150])) = b
	Fn25600(m, 83502940, 3)
	a = m.M
	return
}
func Fn22605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8270)
}
func Fn22625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8246)
}
func Fn22627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8315) < 2)
}
func Fn22629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8076) < 14) & base.B2i32(uint32(a+-8088) < 4294967290) & base.B2i32(a&8094 != 8078)
}
func Fn22635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	return
}
func Fn22636(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1151])) = b
	*(*int32)(unsafe.Add(a, _consts[1152])) = b
	Fn25600(m, 83504860, 2)
	a = m.M
	return
}
func Fn22647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8260)
}
func Fn22656(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1153])) = b
	Fn25600(m, 83504884, 1)
	a = m.M
	return
}
func Fn22662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8265) < 2)
}
func Fn22671(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1154])) = b
	*(*int32)(unsafe.Add(a, _consts[1155])) = b
	Fn25600(m, 83508812, 2)
	a = m.M
	return
}
func Fn22673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8213) < 2)
}
func Fn22676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8231) < 2)
}
func Fn22679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8233) < 2)
}
func Fn22682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8235) < 2)
}
func Fn22685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8237) < 2)
}
func Fn22688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8239) < 2)
}
func Fn22691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8215) < 2)
}
func Fn22694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8217) < 2)
}
func Fn22697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8219) < 2)
}
func Fn22700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8221) < 2)
}
func Fn22703(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8223) < 2)
}
func Fn22706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8225) < 2)
}
func Fn22709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8227) < 2)
}
func Fn22712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8229) < 2)
}
func Fn22714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8213) < 28)
}
func Fn22720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8192)
}
func Fn22724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8248)
}
func Fn22743(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1156]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1156])) = b | 1
	Fn22571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22744(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1157])) = b
	*(*int32)(unsafe.Add(a, _consts[1158])) = b
	Fn25600(m, 83509344, 2)
	a = m.M
	return
}
func Fn22755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8209) < 2)
}
func Fn22756(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return b<<16 | c<<24 | d<<8 | e
}
func Fn22758(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1159]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1159])) = b | 1
	Fn22582(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8291) < 2)
}
func Fn22774(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1160]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1160])) = b | 1
	Fn22242(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8285) < 2)
}
func Fn22789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn22790(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1161])) = -1082130432
	*(*int32)(unsafe.Add(a, _consts[1162])) = b
	return
}
func Fn22792(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[1162])) = a
	*(*int32)(unsafe.Add(b, _consts[1161])) = a
	return
}
func Fn22798(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1163]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1163])) = b | 1
	Fn22547(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22800(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1164])) = b
	*(*uint8)(unsafe.Add(a, _consts[1165])) = uint8(b)
	Fn25600(m, 83511676, 1)
	a = m.M
	return
}
func Fn22806(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1166])) = b
	Fn25600(m, 83512004, 1)
	a = m.M
	return
}
func Fn22807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8241) < 2)
}
func Fn22808(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1167])) = b
	Fn25600(m, 83512012, 1)
	a = m.M
	return
}
func Fn22844(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1168])) = b
	*(*int32)(unsafe.Add(a, _consts[1169])) = b
	Fn25600(m, 83512916, 2)
	a = m.M
	return
}
func Fn22857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-4 == 8252)
}
func Fn22863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 8194)
}
func Fn22868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8305) < 2)
}
func Fn22869(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1170])) = b
	*(*int32)(unsafe.Add(a, _consts[1171])) = b
	*(*int32)(unsafe.Add(a, _consts[1172])) = b
	Fn25600(m, 83513200, 3)
	a = m.M
	return
}
func Fn22876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-8199) < 2)
}
func Fn22888(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1173])) = b
	Fn25600(m, 83514008, 1)
	a = m.M
	return
}
func Fn22893(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1174]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1174])) = b | 1
	Fn22892(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22895(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1175])) = b
	Fn25600(m, 83514524, 1)
	a = m.M
	return
}
func Fn22896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-273) < 2)
}
func Fn22910(m *base.Module, l0 int32) int32 {
	var a int32
	if l0 != 0 {
		return l0
	}
	Fn22909(m)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-6367) < 2)
}
func Fn22921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c int64
	var a, d, e int32
	c = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if l1 != 0 {
		a = l1 + 12
	} else {
		a = 0
	}
	d = Fn25565(m, c, a, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d int32
	_ = c
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = Fn25563(m, b, 0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn22937(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1176]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1176])) = b | 1
	Fn22935(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn22940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn22956(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1177])) = b
	Fn25600(m, 83518164, 1)
	a = m.M
	return
}
func Fn22960(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[1178])) = a
	*(*int32)(unsafe.Add(b, _consts[1179])) = a
	return
}
func Fn22975(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1180])) = b
	*(*int32)(unsafe.Add(a, _consts[1181])) = b
	Fn25600(m, 83519452, 2)
	a = m.M
	return
}
func Fn22979(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1182])) = b
	*(*int32)(unsafe.Add(a, _consts[1183])) = b
	*(*int32)(unsafe.Add(a, _consts[1184])) = b
	Fn25600(m, 83519716, 2)
	a = m.M
	return
}
func Fn22985(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1185])) = b
	*(*int32)(unsafe.Add(a, _consts[1186])) = b
	Fn25600(m, 83520236, 2)
	a = m.M
	return
}
func Fn23007(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1187])) = 511
	return
}
func Fn23019(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1188])) = b
	Fn25600(m, 83522308, 1)
	a = m.M
	return
}
func Fn23061(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1189])) = b
	*(*int32)(unsafe.Add(a, _consts[1190])) = b
	Fn25600(m, 83524396, 1)
	a = m.M
	return
}
func Fn23100(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	return base.B2i32(a&240 != 0)
}
func Fn23110(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1191])) = b
	*(*int32)(unsafe.Add(a, _consts[1192])) = b
	*(*uint8)(unsafe.Add(a, _consts[1193])) = uint8(b)
	Fn25600(m, 83526708, 1)
	a = m.M
	return
}
func Fn23113(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[1194]))
	*(*int32)(unsafe.Add(a, _consts[1194])) = b
	return c
}
func Fn23119(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1194])) = b
	Fn25600(m, 83526972, 1)
	a = m.M
	return
}
func Fn23126(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1195])) = b
	*(*int32)(unsafe.Add(a, _consts[1196])) = b
	Fn25600(m, 83528268, 1)
	a = m.M
	return
}
func Fn23147(m *base.Module) {
	a := m.M
	var f, c, b, d, g, e int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[1197]))
	if c == f {
		goto a
	}
	b = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	Fn23151(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		b = e
		goto b
	}
a:
	return
d:
	return
}
func Fn23168(m *base.Module) {
	a := m.M
	var K, L, s, t, b, d, u, N, O, v, P, e, Q, R, j, k int32
	var S, T, f, U, V, W, X, l, w, Y, x, y, z, A, B, n int32
	var h, Z, i, aa, C, D, E, o, p, F, q, r, ab, G, H, ac int32
	var c, I, ad, ae, af, J, ag, g int32
	var ah, ai int64
	K = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[1198])))
	if L == K {
		Y = 0
		ah = *(*int64)(unsafe.Add(a, _consts[1199]))
		ai = base.I64_div_s(ah, int64(2048))
		x = base.I32_wrap_i64(ai)
		y = 1
		z = x + y
		A = *(*int32)(unsafe.Add(a, _consts[11]))
		B = x + -2
		if B < y {
			p = Y
			F = A
		} else {
			n = 0
			h = A
			for {
				Z = *(*int32)(unsafe.Add(a, uint32(h)))
				if Z&50529027 == 16843009 {
				} else {
					i = 0
					for {
						aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
						if aa&3 == 1 {
						} else {
							Fn23181(m, n+i)
							a = m.M
						}
						C = i + 1
						if C != 4 {
							i = C
							continue
						}
						break
						break
					}
				}
				D = 4
				E = h + D
				o = n + D
				if o < B {
					n = o
					h = E
					continue
				}
				break
				break
			}
			p = o
			F = E
		}
		if z <= p {
		} else {
			q = p
			r = F
			for {
				ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				if ab&3 == 1 {
				} else {
					Fn23181(m, q)
					a = m.M
				}
				G = 1
				H = q + G
				if z != H {
					q = H
					r = r + G
					continue
				}
				break
				break
			}
		}
	} else {
		s = *(*int32)(unsafe.Add(a, _consts[1199]))
		if s < 1 {
		} else {
			t = *(*int32)(unsafe.Add(a, _consts[12]))
			b = t
			for {
				d = *(*int32)(unsafe.Add(a, uint32(b)))
				if d == 0 {
					X = *(*int32)(unsafe.Add(a, uint32(b)+4))
					l = X
				} else {
					u = *(*int32)(unsafe.Add(a, _consts[12]))
					if uint32(b) < uint32(u) {
						e = d
					} else {
						if -1 < d {
							e = d
						} else {
							N = *(*int32)(unsafe.Add(a, _consts[1199]))
							if uint32(u+N) <= uint32(b) {
								e = d
							} else {
								O = *(*int32)(unsafe.Add(a, uint32(b)+4))
								v = O << 1
								if v == 0 {
									e = d
								} else {
									P = *(*int32)(unsafe.Add(a, uint32(v)))
									e = P
								}
							}
						}
					}
					Q = 0
					R = *(*int32)(unsafe.Add(a, _consts[104]))
					j = R + e<<3
					Fn23178(m, j, b)
					a = m.M
					k = *(*int32)(unsafe.Add(a, uint32(j)+32))
					if k == Q {
						W = *(*int32)(unsafe.Add(a, uint32(j)+8))
						l = W
					} else {
						S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
						if S&240 != 0 {
							T = *(*int32)(unsafe.Add(a, uint32(k)+8))
							f = T
						} else {
							f = 4
						}
						U = base.I32_rem_u_s(f+11, f)
						V = *(*int32)(unsafe.Add(a, uint32(b)+8))
						l = (f - U + V*f + 18) & -8
					}
				}
				w = b + l
				if uint32(w) < uint32(t+s) {
					b = w
					continue
				}
				break
				break
			}
		}
	}
	ac = 0
	c = *(*int32)(unsafe.Add(a, _consts[1200]))
	if c == ac {
	} else {
		I = *(*int32)(unsafe.Add(a, _consts[12]))
		if uint32(c) < uint32(I) {
			g = c
		} else {
			ad = *(*int32)(unsafe.Add(a, _consts[1199]))
			if uint32(I+ad) <= uint32(c) {
				g = c
			} else {
				ae = *(*int32)(unsafe.Add(a, uint32(c)))
				if -1 < ae {
					g = c
				} else {
					af = *(*int32)(unsafe.Add(a, uint32(c)+4))
					J = af << 1
					if J == 0 {
						g = c
					} else {
						ag = *(*int32)(unsafe.Add(a, uint32(J)+8))
						g = ag
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, _consts[1200])) = g
	}
	return
}
func Fn23182(m *base.Module, l0 int32) {
	a := m.M
	var b, h, r, s, t, i, u, e, j, c, k, v, w, x, l, y int32
	var f, n, d, o, z, A, B, p, C, g, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, _consts[12]))
		if uint32(b) < uint32(h) {
			e = b
		} else {
			r = *(*int32)(unsafe.Add(a, _consts[1199]))
			if uint32(h+r) <= uint32(b) {
				e = b
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)))
				if -1 < s {
					e = b
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(b)+4))
					i = t << 1
					if i == 0 {
						e = b
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(i)+8))
						e = u
					}
				}
			}
		}
		j = e
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, _consts[12]))
		if uint32(c) < uint32(k) {
			f = c
		} else {
			v = *(*int32)(unsafe.Add(a, _consts[1199]))
			if uint32(k+v) <= uint32(c) {
				f = c
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				if -1 < w {
					f = c
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(c)+4))
					l = x << 1
					if l == 0 {
						f = c
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(l)+8))
						f = y
					}
				}
			}
		}
		n = f
	} else {
		n = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		o = *(*int32)(unsafe.Add(a, _consts[12]))
		if uint32(d) < uint32(o) {
			g = d
		} else {
			z = *(*int32)(unsafe.Add(a, _consts[1199]))
			if uint32(o+z) <= uint32(d) {
				g = d
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(d)))
				if -1 < A {
					g = d
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(d)+4))
					p = B << 1
					if p == 0 {
						g = d
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(p)+8))
						g = C
					}
				}
			}
		}
		q = g
	} else {
		q = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	return
}
func Fn23190(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[1201])) = a
	*(*int32)(unsafe.Add(b, _consts[1202])) = a
	*(*int32)(unsafe.Add(b, _consts[1203])) = a
	return
}
func Fn23205(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1204])) = b
	Fn25600(m, 83530108, 1)
	a = m.M
	return
}
func Fn23209(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2426)
}
func Fn23213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2430)
}
func Fn23221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2351) < 2)
}
func Fn23225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2345) < 2)
}
func Fn23229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2378)
}
func Fn23233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2347) < 2)
}
func Fn23237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2405) < 2)
}
func Fn23242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2403) < 2)
}
func Fn23246(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1205])) = b
	*(*int32)(unsafe.Add(a, _consts[1206])) = b
	*(*int32)(unsafe.Add(a, _consts[1207])) = b
	Fn25600(m, 83532752, 3)
	a = m.M
	return
}
func Fn23249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2367) < 2)
}
func Fn23253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2389) < 2)
}
func Fn23257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2339) < 2)
}
func Fn23260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 358)
}
func Fn23264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2393) < 10)
}
func Fn23268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2413) < 2)
}
func Fn23272(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2434)
}
func Fn23277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2387) < 2)
}
func Fn23281(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2369) < 2)
}
func Fn23287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2373) < 14)
}
func Fn23291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2343) < 2)
}
func Fn23296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2398)
}
func Fn23301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2411) < 2)
}
func Fn23305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2424)
}
func Fn23307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2372) < 52)
}
func Fn23311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2363) < 2)
}
func Fn23315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2333) < 2)
}
func Fn23320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2419) < 2)
}
func Fn23324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2337) < 2)
}
func Fn23331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2396)
}
func Fn23334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2360)
}
func Fn23339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2329) < 2)
}
func Fn23343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2409) < 2)
}
func Fn23347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2353) < 2)
}
func Fn23351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2355) < 2)
}
func Fn23356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2417) < 2)
}
func Fn23361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2432)
}
func Fn23365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2421) < 2)
}
func Fn23376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2382)
}
func Fn23382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2374)
}
func Fn23385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2357) < 6)
}
func Fn23395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2365) < 2)
}
func Fn23399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2349) < 2)
}
func Fn23403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2341) < 2)
}
func Fn23409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2394)
}
func Fn23413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2391) < 2)
}
func Fn23417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2415) < 2)
}
func Fn23421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2384)
}
func Fn23423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2328) < 44)
}
func Fn23427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2380)
}
func Fn23431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2335) < 2)
}
func Fn23436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 2376)
}
func Fn23441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2407) < 2)
}
func Fn23448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2331) < 2)
}
func Fn23455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn23457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2661) < 2)
}
func Fn23460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn23468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2475) < 2)
}
func Fn23502(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1208]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1208])) = b | 1
	Fn23481(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn23727(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1209])) = b
	*(*int32)(unsafe.Add(a, _consts[1210])) = b
	*(*int32)(unsafe.Add(a, _consts[1211])) = b
	Fn25600(m, 83660112, 3)
	a = m.M
	return
}
func Fn23774(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1212])) = b
	Fn25600(m, 83668340, 1)
	a = m.M
	return
}
func Fn23896(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1213])) = b
	Fn25600(m, 83669484, 1)
	a = m.M
	return
}
func Fn23963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2559) < 50) & base.B2i32(uint32(a+-2593) < 4294967274)
}
func Fn23965(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2575) < 44) & base.B2i32(uint32(a+-2615) < 4294967260)
}
func Fn23970(m *base.Module, l0 int32, l1 float64) float64 {
	r := m.M
	var i, a int64
	var f, g, h int32
	var s, j, k, l, n, o, b, c, p, q, t, e, d float64
	if base.F64_ne(l1, l1) != 0 {
		e = l1
		goto a
	}
	i = base.I64_reinterpret_f64(l1)
	f = base.I32_wrap_i64(int64(uint64(i) >> 63))
	a = int64(uint64(i)>>32) & 2147483647
	if 1082532650 < uint64(a) {
		goto c
	}
	if uint64(a) <= 1071001154 {
		goto d
	}
	if uint64(a) <= 1072734898 {
		goto e
	}
f:
	s = *(*float64)(unsafe.Add(r, uint32(f<<3)+uint32(_consts[1214])))
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1, float64(1.4426950408889634)), s))
g:
	j = base.F64_convert_i32_s(g)
	k = base.F64_add(l1, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	h = g
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if h == 0 {
		e = q
		goto a
	}
	t = Fn25640(m, q, h)
	r = m.M
	d = t
b:
	return base.F64_mul(base.F64_add(d, base.F64_div(float64(-1), d)), float64(0.5))
a:
	d = e
	goto b
i:
	e = base.F64_add(l1, float64(1))
	goto a
e:
	g = f ^ 1 - f
	goto g
d:
	if uint64(a) <= 1043333120 {
		goto i
	}
	n = l1
	h = 0
	o = float64(0)
	b = l1
	goto h
c:
	if 2146435072 < uint64(a) {
		e = l1
		goto a
	}
	if base.F64_gt(l1, float64(709.782712893384)) != 0 {
		d = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(l1, float64(-745.1332191019411)) == 0 {
		goto f
	}
	d = float64(0)
	goto b
}
func Fn23973(m *base.Module, l0 int32, l1 float64) float64 {
	r := m.M
	var i, a int64
	var f, g, h int32
	var s, j, k, l, n, o, b, c, p, q, t, e, d float64
	if base.F64_ne(l1, l1) != 0 {
		e = l1
		goto a
	}
	i = base.I64_reinterpret_f64(l1)
	f = base.I32_wrap_i64(int64(uint64(i) >> 63))
	a = int64(uint64(i)>>32) & 2147483647
	if 1082532650 < uint64(a) {
		goto c
	}
	if uint64(a) <= 1071001154 {
		goto d
	}
	if uint64(a) <= 1072734898 {
		goto e
	}
f:
	s = *(*float64)(unsafe.Add(r, uint32(f<<3)+uint32(_consts[1214])))
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1, float64(1.4426950408889634)), s))
g:
	j = base.F64_convert_i32_s(g)
	k = base.F64_add(l1, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	h = g
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if h == 0 {
		e = q
		goto a
	}
	t = Fn25640(m, q, h)
	r = m.M
	d = t
b:
	return base.F64_mul(base.F64_add(d, base.F64_div(float64(1), d)), float64(0.5))
a:
	d = e
	goto b
i:
	e = base.F64_add(l1, float64(1))
	goto a
e:
	g = f ^ 1 - f
	goto g
d:
	if uint64(a) <= 1043333120 {
		goto i
	}
	n = l1
	h = 0
	o = float64(0)
	b = l1
	goto h
c:
	if 2146435072 < uint64(a) {
		e = l1
		goto a
	}
	if base.F64_gt(l1, float64(709.782712893384)) != 0 {
		d = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(l1, float64(-745.1332191019411)) == 0 {
		goto f
	}
	d = float64(0)
	goto b
}
func Fn24008(m *base.Module, l0 int32, l1 float64) float64 {
	s := m.M
	var i, b int64
	var f, g, h int32
	var t, j, k, l, n, o, c, d, p, q, u, e, a, r float64
	if base.F64_ne(l1, l1) != 0 {
		e = l1
		goto a
	}
	i = base.I64_reinterpret_f64(l1)
	f = base.I32_wrap_i64(int64(uint64(i) >> 63))
	b = int64(uint64(i)>>32) & 2147483647
	if 1082532650 < uint64(b) {
		goto c
	}
	if uint64(b) <= 1071001154 {
		goto d
	}
	if uint64(b) <= 1072734898 {
		goto e
	}
f:
	t = *(*float64)(unsafe.Add(s, uint32(f<<3)+uint32(_consts[1214])))
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1, float64(1.4426950408889634)), t))
g:
	j = base.F64_convert_i32_s(g)
	k = base.F64_add(l1, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	h = g
	o = l
	c = base.F64_sub(k, l)
h:
	d = base.F64_mul(c, c)
	p = base.F64_sub(c, base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(c, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if h == 0 {
		e = q
		goto a
	}
	u = Fn25640(m, q, h)
	s = m.M
	a = u
b:
	r = base.F64_div(float64(1), a)
	return base.F64_div(base.F64_sub(a, r), base.F64_add(a, r))
a:
	a = e
	goto b
i:
	e = base.F64_add(l1, float64(1))
	goto a
e:
	g = f ^ 1 - f
	goto g
d:
	if uint64(b) <= 1043333120 {
		goto i
	}
	n = l1
	h = 0
	o = float64(0)
	c = l1
	goto h
c:
	if 2146435072 < uint64(b) {
		e = l1
		goto a
	}
	if base.F64_gt(l1, float64(709.782712893384)) != 0 {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(l1, float64(-745.1332191019411)) == 0 {
		goto f
	}
	a = float64(0)
	goto b
}
func Fn24041(m *base.Module, l0 int32, l1 float64) float64 {
	r := m.M
	var i, a int64
	var f, g, h int32
	var s, j, k, l, n, o, b, c, p, q, t, d, e float64
	if base.F64_ne(l1, l1) != 0 {
		d = l1
		goto a
	}
	i = base.I64_reinterpret_f64(l1)
	f = base.I32_wrap_i64(int64(uint64(i) >> 63))
	a = int64(uint64(i)>>32) & 2147483647
	if 1082532650 < uint64(a) {
		goto c
	}
	if uint64(a) <= 1071001154 {
		goto d
	}
	if uint64(a) <= 1072734898 {
		goto e
	}
f:
	s = *(*float64)(unsafe.Add(r, uint32(f<<3)+uint32(_consts[1214])))
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l1, float64(1.4426950408889634)), s))
g:
	j = base.F64_convert_i32_s(g)
	k = base.F64_add(l1, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	h = g
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if h == 0 {
		d = q
		goto a
	}
	t = Fn25640(m, q, h)
	r = m.M
	e = t
b:
	return base.F64_add(e, float64(-1))
a:
	e = d
	goto b
i:
	d = base.F64_add(l1, float64(1))
	goto a
e:
	g = f ^ 1 - f
	goto g
d:
	if uint64(a) <= 1043333120 {
		goto i
	}
	n = l1
	h = 0
	o = float64(0)
	b = l1
	goto h
c:
	if 2146435072 < uint64(a) {
		d = l1
		goto a
	}
	if base.F64_gt(l1, float64(709.782712893384)) != 0 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(l1, float64(-745.1332191019411)) == 0 {
		goto f
	}
	e = float64(0)
	goto b
}
func Fn24062(m *base.Module, l0 int32, l1 float64) float64 {
	return base.F64_div(base.F64_mul(l1, float64(180)), float64(3.141592653589793))
}
func Fn24110(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1215]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1215])) = b | 1
	Fn23996(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn24118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2529) < 2)
}
func Fn24129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2649) < 2)
}
func Fn24141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2531) < 2)
}
func Fn24175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2473) < 2)
}
func Fn24319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2535) < 2)
}
func Fn24325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2325) < 112)
}
func Fn24331(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1216])) = b
	Fn25600(m, 83698004, 1)
	a = m.M
	return
}
func Fn24334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2655) < 2)
}
func Fn24335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2549) < 2)
}
func Fn24348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2495) < 2)
}
func Fn24351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2657) < 2)
}
func Fn24365(m *base.Module, l0 int64) int32 {
	return base.B2i32(uint64(l0+2147483648) < 4294967296)
}
func Fn24374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2845) < 38) & base.B2i32(uint32(a+-2881) < 4294967272)
}
func Fn24409(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1217]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1217])) = b | 1
	Fn24393(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn24420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2295) < 2)
}
func Fn24425(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1218])) = b
	Fn25600(m, 83701756, 1)
	a = m.M
	return
}
func Fn24429(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1219])) = b
	Fn25600(m, 83702012, 1)
	a = m.M
	return
}
func Fn24430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2841) < 2)
}
func Fn24431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2653) < 2)
}
func Fn24473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24486(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1220])) = b
	*(*int32)(unsafe.Add(a, _consts[1221])) = b
	*(*int32)(unsafe.Add(a, _consts[1222])) = b
	Fn25600(m, 83703036, 3)
	a = m.M
	return
}
func Fn24487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24614(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1223]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1223])) = b | 1
	Fn24220(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn24615(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1224])) = b
	*(*int32)(unsafe.Add(a, _consts[1225])) = b
	Fn25600(m, 83707936, 2)
	a = m.M
	return
}
func Fn24621(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1226])) = b
	Fn25600(m, 83707952, 1)
	a = m.M
	return
}
func Fn24627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2497) < 2)
}
func Fn24629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24630(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[1227]))
		return e
	}
	if b == 1 {
		c = 89449448
	} else {
		c = 89449452
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn24632(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2843) < 2)
}
func Fn24663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2439) < 2)
}
func Fn24682(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1228])) = b
	*(*int32)(unsafe.Add(a, _consts[1229])) = b
	Fn25600(m, 83709556, 2)
	a = m.M
	return
}
func Fn24706(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = d + -6
	if uint32(b) < 4 {
		e = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[1230])))
		c = e
	} else {
		c = l0 + 12
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	return f
}
func Fn24707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2437) < 2)
}
func Fn24709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-2537) < 2)
}
func Fn24714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5641) < 20) & base.B2i32(uint32(a+-5653) < 4294967288)
}
func Fn24735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5122) < 122)
}
func Fn24737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn24740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5122) < 122)
}
func Fn24763(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1231])) = 100
	return
}
func Fn24764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(a&-2 == 5120)
}
func Fn24789(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1232])) = 65535
	return
}
func Fn25009(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1233]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1233])) = b | 1
	Fn24793(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn25015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5119) < 132)
}
func Fn25020(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5327) < 170)
}
func Fn25025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5119) < 378) & base.B2i32(uint32(a+-5327) < 4294967220)
}
func Fn25027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5327) < 170)
}
func Fn25031(m *base.Module) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[1234]))
	if b&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1234])) = b | 1
	Fn24795(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn25033(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, _consts[1235])) = b
	Fn25600(m, 83716804, 1)
	a = m.M
	return
}
func Fn25036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = base.I32_div_s(l0-d, int32(2048))
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
}
func Fn25038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	return base.B2i32(uint32(a+-5515) < 2)
}
func Fn25060(m *base.Module, l0 int64) {
	a := m.M
	var b, l, n, c, e, d, f, g, h, i int32
	var j, k int64
	b = base.I32_wrap_i64(l0)
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25239(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
	if e != 1 {
		goto b
	}
	Fn88(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	f = base.I32_wrap_i64(j)
	g = int32(1) << (uint(f) % 32)
	Fn86(m, d-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(j)>>5)))), f)
	a = m.M
d:
	if b == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	h = base.I32_wrap_i64(k)
	i = int32(1) << (uint(h) % 32)
	Fn86(m, b-i, int32(int64(i)+int64(base.I32_wrap_i64(int64(uint64(k)>>5)))), h)
	a = m.M
a:
	return
c:
	return
}
func Fn25061(m *base.Module, l0 int64, l1 float64) {
	a := m.M
	var c, d int32
	var b float32
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	b = base.F32_demote_f64(l1)
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn25375(m, d+24, b, b)
	a = m.M
	return
}
func Fn25065(m *base.Module, l0 int64) {
	a := m.M
	var b, c, d, e int32
	b = base.I32_wrap_i64(l0)
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25242(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	return
b:
	return
}
func Fn25066(m *base.Module, l0 int64, l1 float64, l2 float64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25390(m, c, base.F32_demote_f64(l1), base.F32_demote_f64(l2))
	a = m.M
	return
}
func Fn25067(m *base.Module, l0 int64, l1 float64, l2 float64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25392(m, c, base.F32_demote_f64(l1), base.F32_demote_f64(l2))
	a = m.M
	return
}
func Fn25068(m *base.Module, l0 int64, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25393(m, c, base.F32_demote_f64(l1), base.F32_demote_f64(l2), base.F32_demote_f64(l3), base.F32_demote_f64(l4), base.F32_demote_f64(l5), base.F32_demote_f64(l6))
	a = m.M
	return
}
func Fn25069(m *base.Module, l0 int64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25394(m, c)
	a = m.M
	return
}
func Fn25071(m *base.Module, l0 int64, l1 float64, l2 float64, l3 float64, l4 float64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25399(m, c, base.F32_demote_f64(l1), base.F32_demote_f64(l2), base.F32_demote_f64(l3), base.F32_demote_f64(l4))
	a = m.M
	return
}
func Fn25072(m *base.Module, l0 int64) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0))+4))
	Fn25265(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn25077(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, b, g, a, d, h, i, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	b = 0
	if uint32(l1+-8288) < 5 {
		a = b
		goto a
	}
	if uint32(l1+-8234) < 5 {
		a = b
		goto a
	}
	if uint32(l1+-8203) < 5 {
		a = b
		goto a
	}
	if uint32(l1) < 32 {
		a = b
		goto a
	}
	if uint32(l1+-127) < 33 {
		a = b
		goto a
	}
	if 4294967055 < uint32(l1+-918000) {
		a = b
		goto a
	}
	if l1 == 65279 {
		a = b
		goto a
	}
	if l1&-16 == 65024 {
		a = b
		goto a
	}
	g = Fn25140(m, f, l1)
	c = m.M
	a = g ^ 1
a:
	if a == 0 {
		goto b
	}
	d = Fn25141(m, l1)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d != 0 {
		e = d
		goto d
	}
b:
	i = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	e = i
d:
	return e
c:
	return 0
}
func Fn25085(m *base.Module, l0 int64, l1 int32) {
	c := m.M
	var b, a, d int32
	b = base.I32_wrap_i64(l0)
	a = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if a < 1 {
	} else {
		if a == 0 {
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(b)+20))
			base.MemoryCopy(m, l1, d, a)
		}
	}
	return
}
func Fn25088(m *base.Module) {
	a := m.M
	var h, i, b, j, e, f, k, c, d, l, g int32
	h = *(*int32)(unsafe.Add(a, _consts[1236]))
	if h != -1 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn24(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	g = 89449856
e:
	*(*int32)(unsafe.Add(a, _consts[1236])) = g
	m.G0 = b + 16
c:
	return
a:
	Fn19(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn83(m, k)
	a = m.M
	if c == 0 {
		goto b
	}
	d = Fn90(m, f, 4)
	a = m.M
	if d != 0 {
		goto f
	}
	Fn88(m, c)
	a = m.M
b:
	Fn19(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = Fn23(m, d, c)
	a = m.M
	if l == 0 {
		g = d
		goto e
	}
	Fn88(m, c)
	a = m.M
	Fn88(m, d)
	a = m.M
	goto a
}
func Fn25100(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0+-4096, int32(20))
	if 11 < uint32(a) {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[1237])))
		b = c
	}
	return b
}
func Fn25106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, f, h, i, w, x, j, y, b, k, l, e, z, n, A int32
	var g int32
	var c, B, C, D, E, o, d, p, q, r, s, t, F, G, H int64
	if l0 == -2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 47 {
		goto c
	}
b:
	v = m.G0
	f = v - 16
	m.G0 = f
	h = Fn25109(m, l1, f+12, 89449876, 89449880, 1)
	a = m.M
	i = -1
	if h != i {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	j = i
e:
	m.G0 = f + 16
	return j
c:
	y = m.G0
	b = y - 64
	m.G0 = b
	k = -1
	l = Fn34(m, l0, (l3^k)&1, l1, b)
	a = m.M
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	g = k
a:
	m.G0 = b + 64
	return g
d:
	w = *(*int32)(unsafe.Add(a, _consts[1238]))
	x = Fn25097(m, h, w, l2, l3)
	a = m.M
	j = x
	goto e
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	p = base.I64_div_u_s(o, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	r = base.I64_div_u_s(q, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	t = base.I64_div_u_s(s, d)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = t
	F = s - t*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(F)
	G = q - r*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(G)
	H = o - p*d
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(H)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	n = (z + -1) & 255
	if 6 < uint32(n) {
		g = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[1239])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = A
	g = e
	goto a
}
func Fn25116(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.M
	var f, g, a, c, d int32
	var h, e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	g = m.G0
	a = g - 16
	m.G0 = a
	c = Fn32(m, f, l1, l2&255, a+8)
	b = m.M
	if c == 0 {
		h = *(*int64)(unsafe.Add(b, uint32(a)+8))
		e = h
	} else {
		if c == 76 {
			d = 70
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[1])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn25126(m *base.Module) {
	a := m.M
	var f, s, g, k, I, J, l, t, n, o, K, u, L, v, c, h int32
	var N, b, w, x, i, O, P, Q, R, S, p, q, j, T, U, y int32
	var z, A, B, V, C, W, D, E, r, F, G, d, X, Y, Z, aa int32
	var H, ab, ac, ad, e, ae int32
	_ = aa
	f = 68806173
	Fn25088(m)
	a = m.M
	s = Fn52(m, f, 61)
	a = m.M
	if s != f {
		goto e
	}
	h = 0
f:
	if h == 0 {
		goto c
	}
	N = m.G0
	b = N - 160
	m.G0 = b
	w = -1
	x = Fn25109(m, h, b+156, 89449884, 89449888, 1)
	a = m.M
	if x == w {
		e = w
		goto a
	}
	i = -1
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1240]))
	Q = Fn25106(m, x, P, b+8, O)
	a = m.M
	if Q == i {
		e = i
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R&61440 == 16384 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 54
	e = i
a:
	m.G0 = b + 160
	if e == 0 {
		goto c
	}
	Fn25125(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	Fn36(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
e:
	g = 0
	k = s - f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1241]))))
	if I != 0 {
		c = g
		goto b
	}
	J = 0
	l = *(*int32)(unsafe.Add(a, _consts[1236]))
	if l == J {
		c = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == 0 {
		c = g
		goto b
	}
	n = t
	o = l + 4
i:
	K = Fn59(m, f, n, k)
	a = m.M
	if K != 0 {
		goto j
	}
	u = n + k
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L == 61 {
		goto k
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v != 0 {
		n = v
		o = o + 4
		goto i
	}
	c = g
b:
	h = c
	goto f
k:
	c = u + 1
	goto b
g:
	S = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	q = Fn25635(m, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1240]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if T != 46 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if U != 0 {
		goto d
	}
	y = 1
	z = 0
	A = q + y
	D = A
	E = y
	r = z
	F = A
	G = z
l:
	d = Fn83(m, D+G+1)
	a = m.M
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 48
	e = i
	goto a
d:
	B = q + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = base.B2i32(V != 0)
	W = Fn25635(m, j)
	a = m.M
	D = B + C
	E = S
	r = C
	F = B
	G = W
	goto l
m:
	X = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(X)
	Y = Fn60(m, d+1, p)
	a = m.M
	if r == 0 {
		goto n
	}
	Z = 47
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(Z)
n:
	if E != 0 {
		goto o
	}
	aa = Fn60(m, Y+q+r, j)
	a = m.M
o:
	H = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1242]))
	*(*int32)(unsafe.Add(a, _consts[1242])) = d
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[1243])))
	if ac == H {
		goto p
	}
	Fn88(m, ab)
	a = m.M
p:
	ad = 1
	*(*uint8)(unsafe.Add(a, _consts[1243])) = uint8(ad)
	e = H
	goto a
h:
	return
}
func Fn25129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	if 127 < uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
a:
	return c
b:
	c = k
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[1244]))
	if f != 0 {
		h = f
		goto d
	}
	g = 89449904
	*(*int32)(unsafe.Add(b, _consts[1244])) = g
	h = g
d:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l != 0 {
		goto e
	}
	if a&-128 == 57216 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 25
g:
	k = -1
	goto b
e:
	if 2047 < uint32(a) {
		goto h
	}
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
f:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
h:
	if uint32(a) < 55296 {
		goto i
	}
	if a&-8192 != 57344 {
		goto j
	}
i:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
j:
	if !(1048575 < uint32(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
		t = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		u = int32(uint32(a)>>6)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
		v = int32(uint32(a)>>12)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
		c = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 25
	goto g
}
func Fn25136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	d = Fn25134(m, l0, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn25137(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, d, e, c, f, g, h, i int32
	var j, k, l int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b+-8)))
		d = base.I32_wrap_i64(j)
		e = int32(1) << (uint(d) % 32)
		Fn86(m, b-e, int32(int64(e)+int64(base.I32_wrap_i64(int64(uint64(j)>>5)))), d)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(c+-8)))
		f = base.I32_wrap_i64(k)
		g = int32(1) << (uint(f) % 32)
		Fn86(m, c-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(k)>>5)))), f)
		a = m.M
	}
	if l0 == 0 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
		h = base.I32_wrap_i64(l)
		i = int32(1) << (uint(h) % 32)
		Fn86(m, l0-i, int32(int64(i)+int64(base.I32_wrap_i64(int64(uint64(l)>>5)))), h)
		a = m.M
	}
	return n
}
func Fn25138(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn88(m, c)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn88(m, d)
	a = m.M
	Fn88(m, l0)
	a = m.M
	e = Fn92(m, b)
	a = m.M
	return e
}
func Fn25142(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, e, g, b int32
	a = 0
	for {
		f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
		if f != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	d = a + 1
	e = Fn84(m, a+17, 4)
	c = m.M
	if e == 0 {
		g = 0
		*(*int32)(unsafe.Add(c, _consts[1])) = 48
		b = g
	} else {
		*(*int64)(unsafe.Add(c, uint32(e)+8)) = base.I64_extend_i32_u(d)<<5 | 4
		b = e + 16
	}
	if b == 0 {
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, b, l0, d)
		}
	}
	return b
}
func Fn25145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == c {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = Fn59(m, e, f, -1)
		a = m.M
		return g
	}
	if b < c {
		d = -1
	} else {
		d = 1
	}
	return d
}
func Fn25176(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn25207(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn25240(m *base.Module, l0 int32) {
	a := m.M
	var b, d, k, l, n, o, c, e, f, p, g, h int32
	var i, j int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
		if d != 1 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if k != 2 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+40))
				Fn25424(m, l)
				a = m.M
			}
			Fn88(m, b)
			a = m.M
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25302(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c == 0 {
	} else {
		i = *(*int64)(unsafe.Add(a, uint32(c+-8)))
		e = base.I32_wrap_i64(i)
		f = int32(1) << (uint(e) % 32)
		Fn86(m, c-f, int32(int64(f)+int64(base.I32_wrap_i64(int64(uint64(i)>>5)))), e)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	Fn88(m, p)
	a = m.M
	if l0 == 0 {
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
		g = base.I32_wrap_i64(j)
		h = int32(1) << (uint(g) % 32)
		Fn86(m, l0-h, int32(int64(h)+int64(base.I32_wrap_i64(int64(uint64(j)>>5)))), g)
		a = m.M
	}
	return
}
func Fn25245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32, l4 int32) {
	a := m.M
	var b, d, j, k, l, c, e, n, o, p, f, q, r int32
	var g, h, i float32
	var s, t, u int64
	b = Fn83(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
	g = float32(1)
	if base.F32_gt(l3, g) != 0 {
		h = g
	} else {
		h = l3
	}
	if base.F32_lt(l3, float32(0)) != 0 {
		i = float32(0)
	} else {
		i = h
	}
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = i
	if l4 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4575657221408423936
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1065353216
	} else {
		d = b + 16
		s = *(*int64)(unsafe.Add(a, uint32(l4)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(d))) = u
	}
	j = Fn25423(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
		if e != 1 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if n != 2 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+40))
				Fn25424(m, o)
				a = m.M
			}
			Fn88(m, c)
			a = m.M
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
		if f != 1 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if q != 2 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(b)+40))
				Fn25424(m, r)
				a = m.M
			}
			Fn88(m, b)
			a = m.M
		}
	}
	return
}
func Fn25246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25302(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	return
}
func Fn25247(m *base.Module, l0 int32, l1 int32, l2 float32) {
	a := m.M
	var b, c, d, e, f, g int32
	if l1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25302(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*float32)(unsafe.Add(a, uint32(g)+116)) = l2
	return
}
func Fn25252(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) {
	a := m.M
	var o, e, p, c, f, g, d, h, b, q, r, s, t, i, u, j int32
	var k, l, v, n, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*float32)(unsafe.Add(a, uint32(o)+64)) = l1
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = e
	if l2 == e {
	} else {
		if l3 < 1 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(c)+72))
			g = f + l3
			d = *(*int32)(unsafe.Add(a, uint32(c)+76))
			if g <= d {
				j = c
				k = f
			} else {
				if d != 0 {
					h = d
				} else {
					h = 8
				}
				b = h
				for {
					if b < g {
						b = b << 1
						continue
					}
					break
					break
				}
				q = *(*int32)(unsafe.Add(a, uint32(c)+68))
				r = Fn89(m, q, b<<2)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(s)+68)) = r
				t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				*(*int32)(unsafe.Add(a, uint32(t)+76)) = b
				i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				u = *(*int32)(unsafe.Add(a, uint32(i)+72))
				j = i
				k = u
			}
			l = l3 << 2
			if l == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(j)+68))
				base.MemoryCopy(m, v+k<<2, l2, l)
			}
			n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			w = *(*int32)(unsafe.Add(a, uint32(n)+72))
			*(*int32)(unsafe.Add(a, uint32(n)+72)) = w + l3
		}
	}
	return
}
func Fn25254(m *base.Module, l0 int32, l1 float32, l2 float32) {
	b := m.M
	var e, c, f, d, a int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = e + 24
	f = m.G0
	d = 32
	a = f - d
	m.G0 = a
	*(*float32)(unsafe.Add(b, uint32(a)+28)) = l2
	*(*float32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 4575657221408423936
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 1065353216
	Fn25374(m, c, a+8, c)
	b = m.M
	m.G0 = a + d
	return
}
func Fn25255(m *base.Module, l0 int32, l1 float32, l2 float32) {
	b := m.M
	var f, c, g, d, a int32
	var e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = f + 24
	g = m.G0
	d = 32
	a = g - d
	m.G0 = a
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*float32)(unsafe.Add(b, uint32(a)+20)) = l2
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = e
	*(*float32)(unsafe.Add(b, uint32(a)+8)) = l1
	Fn25374(m, c, a+8, c)
	b = m.M
	m.G0 = a + d
	return
}
func Fn25256(m *base.Module, l0 int32, l1 float32) {
	a := m.M
	var g, c, h, d, b int32
	var e, f float32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = g + 24
	h = m.G0
	d = 32
	b = h - d
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn25664(m, l1)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = e
	f = Fn25651(m, l1)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*float32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = base.F32_neg(f)
	Fn25374(m, c, b+8, c)
	a = m.M
	m.G0 = b + d
	return
}
func Fn25257(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 1
	d = Fn25391(m, b, 0, c)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(d))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + c
	return
}
func Fn25258(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var b, g, c, h, i, d, e int32
	var f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g != 0 {
	} else {
		c = 1
		h = Fn25391(m, b, 0, c)
		a = m.M
		f = 0
		*(*int64)(unsafe.Add(a, uint32(h))) = f
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + c
	}
	d = 1
	e = Fn25391(m, b, d, d)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(e))) = l1
	return
}
func Fn25259(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var b, f, d, g, h, c, i int32
	var e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
	} else {
		d = 1
		g = Fn25391(m, b, 0, d)
		a = m.M
		e = 0
		*(*int64)(unsafe.Add(a, uint32(g))) = e
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + d
	}
	c = Fn25391(m, b, 2, 3)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = l6
	*(*float32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(c))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 1
	return
}
func Fn25260(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var b, c, d, e, h, i, j int32
	var f, g float32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 0
	Fn25395(m, b, 12)
	a = m.M
	d = 1
	e = Fn25391(m, b, c, d)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(e))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + d
	f = base.F32_add(l1, l3)
	Fn25392(m, b, f, l2)
	a = m.M
	g = base.F32_add(l2, l4)
	Fn25392(m, b, f, g)
	a = m.M
	Fn25392(m, b, l1, g)
	a = m.M
	Fn25392(m, b, l1, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == c {
	} else {
		j = Fn25391(m, b, 3, 1)
		a = m.M
		k = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(j))) = k
	}
	return
}
func Fn25261(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32, l5 float32, l6 float32) {
	a := m.M
	var b, k, l, n, x, y, z int32
	var o, c, p, d, e, q, r, s, h, t, u, f, i, v, g, j float32
	var w float32
	var A int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.F32_mul(l4, float32(0.5))
	if base.F32_lt(l6, o) != 0 {
		goto b
	}
	c = o
c:
	p = base.F32_mul(l3, float32(0.5))
	if base.F32_lt(l5, p) != 0 {
		goto d
	}
	d = p
e:
	if base.F32_ne(d, float32(0)) != 0 {
		goto a
	}
	if base.F32_ne(c, float32(0)) != 0 {
		goto a
	}
	Fn25397(m, b, l1, l2, l3, l4)
	a = m.M
f:
	return
b:
	c = l6
	goto c
a:
	Fn25395(m, b, 28)
	a = m.M
	k = 0
	l = 1
	n = Fn25391(m, b, k, l)
	a = m.M
	e = base.F32_add(l2, c)
	*(*float32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*float32)(unsafe.Add(a, uint32(n))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x + l
	q = float32(0.5522848)
	r = base.F32_mul(c, q)
	s = base.F32_sub(e, r)
	h = base.F32_add(l1, d)
	t = base.F32_mul(d, q)
	u = base.F32_sub(h, t)
	Fn25393(m, b, l1, s, u, l2, h, l2)
	a = m.M
	f = base.F32_add(l1, l3)
	i = base.F32_sub(f, d)
	Fn25392(m, b, i, l2)
	a = m.M
	v = base.F32_add(i, t)
	Fn25393(m, b, v, l2, f, s, f, e)
	a = m.M
	g = base.F32_add(l2, l4)
	j = base.F32_sub(g, c)
	Fn25392(m, b, f, j)
	a = m.M
	w = base.F32_add(j, r)
	Fn25393(m, b, f, w, v, g, i, g)
	a = m.M
	Fn25392(m, b, h, g)
	a = m.M
	Fn25393(m, b, u, g, l1, w, l1, j)
	a = m.M
	Fn25392(m, b, l1, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == k {
		goto g
	}
	z = Fn25391(m, b, 3, 1)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = A
g:
	goto f
d:
	d = l5
	goto e
}
func Fn25262(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var b, g, h, i, r, s, t int32
	var c, j, k, l, d, n, o, p, e, q, f float32
	var u int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	Fn25395(m, b, 20)
	a = m.M
	h = 1
	i = Fn25391(m, b, g, h)
	a = m.M
	c = base.F32_sub(l2, l4)
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*float32)(unsafe.Add(a, uint32(i))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + h
	j = float32(0.5522848)
	k = base.F32_mul(l3, j)
	l = base.F32_add(l1, k)
	d = base.F32_add(l1, l3)
	n = base.F32_mul(l4, j)
	o = base.F32_sub(l2, n)
	Fn25393(m, b, l, c, d, o, d, l2)
	a = m.M
	p = base.F32_add(l2, n)
	e = base.F32_add(l2, l4)
	Fn25393(m, b, d, p, l, e, l1, e)
	a = m.M
	q = base.F32_sub(l1, k)
	f = base.F32_sub(l1, l3)
	Fn25393(m, b, q, e, f, p, f, l2)
	a = m.M
	Fn25393(m, b, f, o, q, c, l1, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == g {
	} else {
		t = Fn25391(m, b, 3, 1)
		a = m.M
		u = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(t))) = u
	}
	return
}
func Fn25265(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c int32
	var d int64
	Fn25266(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	return
}
func Fn25267(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c int32
	var d int64
	Fn25268(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	return
}
func Fn25270(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var c, e, b, f, g, h, o, p, q, r, d, i int32
	var j, s, k int64
	var l, n float32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	Fn25395(m, b, 12)
	a = m.M
	g = 1
	h = Fn25391(m, b, f, g)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(h))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + g
	l = base.F32_add(l1, l3)
	Fn25392(m, b, l, l2)
	a = m.M
	n = base.F32_add(l2, l4)
	Fn25392(m, b, l, n)
	a = m.M
	Fn25392(m, b, l1, n)
	a = m.M
	Fn25392(m, b, l1, l2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == f {
	} else {
		q = Fn25391(m, b, 3, 1)
		a = m.M
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(q))) = s
	}
	Fn25266(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = k
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	return
}
func Fn25271(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 float32) {
	a := m.M
	var c, e, b, f, g, h, o, p, q, r, d, i int32
	var j, s, k int64
	var l, n float32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = j
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	Fn25395(m, b, 12)
	a = m.M
	g = 1
	h = Fn25391(m, b, f, g)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(h))) = l1
	*(*float32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(b)+16)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + g
	l = base.F32_add(l1, l3)
	Fn25392(m, b, l, l2)
	a = m.M
	n = base.F32_add(l2, l4)
	Fn25392(m, b, l, n)
	a = m.M
	Fn25392(m, b, l1, n)
	a = m.M
	Fn25392(m, b, l1, l2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == f {
	} else {
		q = Fn25391(m, b, 3, 1)
		a = m.M
		s = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(q))) = s
	}
	Fn25269(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = k
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	return
}
func Fn25274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float32, l5 float32) float32 {
	a := m.M
	var b, d, h, i, c, e int32
	var f, g int64
	var j float32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = f
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = Fn25273(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn25266(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
		return j
	}
a:
	return float32(0)
}
func Fn25281(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 89449940
	b = *(*int32)(unsafe.Add(a, _consts[1245]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[1245])) = l0
	return l0
}
func Fn25301(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	}
	return l0
}
func Fn25303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = Fn25304(m, l0, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+8))
		return d
	}
	return -1
}
func Fn25309(m *base.Module, l0 int32, l1 float32, l2 float32, l3 float32, l4 int32, l5 int32) float32 {
	var a float32
	var b int32
	a = Fn25311(m, l0, l1, l2, l3, l4, 10592, l5)
	b = m.ExcPending
	if b != 0 {
		return float32(0)
	}
	return a
}
func Fn25313(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, d int32
	var e int64
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + -1
	if b != 1 {
		goto a
	}
	Fn25314(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	c = base.I32_wrap_i64(e)
	d = int32(1) << (uint(c) % 32)
	Fn86(m, l0-d, int32(int64(d)+int64(base.I32_wrap_i64(int64(uint64(e)>>5)))), c)
	a = m.M
a:
	return
b:
	return
}
func Fn25331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, l, z, n, A, B, o, p, q, r, C, s int32
	var D, E, t, u, v, F, b, c, d, e, f, w, G, H, I, J int32
	var x, y, K, L, P, N, O, Q int32
	*(*int64)(unsafe.Add(a, uint32(l0))) = 14408027
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -2949121 < l1 {
		if l1 < 2949121 {
			t = l1
			u = g
			v = h
		} else {
			p = l1
			r = h
			s = g
			o = p
			q = r
			C = s
			for {
				D = o + -5898240
				E = 0 - C
				if 8847360 < uint32(o) {
					p = D
					r = E
					s = q
					o = p
					q = r
					C = s
					continue
				}
				break
				break
			}
			t = D
			u = q
			v = E
		}
	} else {
		j = l1
		l = g
		n = h
		i = j
		k = l
		z = n
		for {
			A = i + 5898240
			B = 0 - z
			if uint32(i) < 4286119936 {
				j = A
				l = B
				n = k
				i = j
				k = l
				z = n
				continue
			}
			break
			break
		}
		t = A
		u = B
		v = k
	}
	F = 1
	b = t
	c = u
	d = v
	e = F
	f = F
	w = 68944352
	for {
		G = (f + d) >> (uint(e) % 32)
		H = (f + c) >> (uint(e) % 32)
		I = *(*int32)(unsafe.Add(a, uint32(w)))
		if -1 < b {
			J = b - I
			x = G + c
			y = d - H
		} else {
			J = I + b
			x = c - G
			y = H + d
		}
		K = 1
		L = e + K
		if L != 23 {
			b = J
			c = x
			d = y
			e = L
			f = f << (uint(K) % 32)
			w = w + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 128
	O = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = (P + N) >> (uint(O) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (Q + N) >> (uint(O) % 32)
	return
}
func Fn25334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, c, d, l, n, o, i, e, f, p, q, r, s, j, t int32
	var u, g, v, k, w, x, h, y, z, A, B int32
	var C, D int64
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = m.G0
	b = E - 16
	m.G0 = b
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = int64(uint64(C) >> 32)
	c = base.I32_wrap_i64(C)
	if c != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
a:
	d = base.I32_wrap_i64(D)
	l = 31
	n = d >> (uint(l) % 32)
	o = c >> (uint(l) % 32)
	i = d ^ n - n | (c ^ o - o)
	e = base.I32_clz(i)
	f = e + -2
	if 1073741823 < uint32(i) {
		goto c
	}
	q = c << (uint(f) % 32)
	r = d << (uint(f) % 32)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	Fn25326(m, b+8, l2)
	a = m.M
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = j >> 31
	u = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(j^t-t)*3688454934+4294967296) >> 32))
	if j < s {
		goto e
	}
	g = u
f:
	v = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = k >> 31
	x = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(k^w-w)*3688454934+4294967296) >> 32))
	if k < v {
		goto g
	}
	h = x
h:
	if 536870911 < uint32(i) {
		goto i
	}
	y = int32(1) << (uint(e+-3) % 32)
	z = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = (int32(int64(h)+int64(y)) + h>>(uint(z)%32)) >> (uint(f) % 32)
	B = (int32(int64(g)+int64(y)) + g>>(uint(z)%32)) >> (uint(f) % 32)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
b:
	m.G0 = b + 16
	return
c:
	p = 2 - e
	q = c >> (uint(p) % 32)
	r = d >> (uint(p) % 32)
	goto d
e:
	g = s - u
	goto f
g:
	h = v - x
	goto h
i:
	A = 2 - e
	*(*int32)(unsafe.Add(a, uint32(l0))) = h << (uint(A) % 32)
	B = g << (uint(A) % 32)
	goto j
}
func Fn25348(m *base.Module, l0 int32) int32 {
	a := m.M
	var e int64
	var f, d, i, c, j, g, b, h int32
	e = base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(120))
	if base.I32_wrap_i64(int64(uint64(e)>>32)) != 0 {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[1])) = 48
		b = i
	} else {
		f = base.I32_wrap_i64(e)
		d = Fn83(m, f)
		a = m.M
		if d != 0 {
			c = 0
			for {
				if f == c {
					g = d
					break
				}
				j = 0
				*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(j)
				c = c + 1
				continue
				break
			}
		} else {
			g = 0
		}
		b = g
	}
	if b == 0 {
	} else {
		h = -1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 0
}
func Fn25355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, b, d, f, g, h, t, u, i, v, w, x, j, y, z int32
	var A, e, B, C, D, E, k, F, G, l, H, I, J, K, n, L int32
	var N, o, p, O, q, r int32
	var P, Q, R int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b+1) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
d:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
b:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if C == e {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(D+E<<3+-8))) = Q
f:
	q = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	r = q
h:
	return r
c:
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 3
	P = *(*int64)(unsafe.Add(a, uint32(f+d<<(uint(g)%32))))
	*(*int64)(unsafe.Add(a, uint32(f+b<<(uint(g)%32)))) = P
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = u + b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = v | 4
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = x + c + -2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = y | 8
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(F) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = G + k<<3
	H = *(*int32)(unsafe.Add(a, uint32(l+-8)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < uint32(H-I+1) {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(J-K+1) < 3 {
		r = 0
		goto h
	}
a:
	n = Fn25358(m, l0, 1)
	a = m.M
	if n != 0 {
		q = n
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(N+o<<3))) = R
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(L+o))) = uint8(p)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + p
	goto f
}
func Fn25370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aa, b, ab, v, ac, ad, ae, w, f, x, af, ag, g, h, y int32
	var z, A, B, C, D, E, F, ah, ai, aj, i, j, G, d, ak, al int32
	var H, I, J, am, an, k, l, ao, c, ap, K, aq, ar, as, L, n int32
	var N, at, au, o, p, O, P, Q, R, S, T, U, V, av, aw, ax int32
	var q, r, W, e, ay, az, X, Y, Z, aA, aB, s, t int32
	u = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u)+88)))
	if aa == u {
	} else {
		b = l0 + 64
		ab = *(*int32)(unsafe.Add(a, uint32(b)))
		v = ab << 3
		if v == 0 {
		} else {
			ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
			base.MemoryCopy(m, ac+ad<<3, ae, v)
		}
		w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = 0
		x = *(*int32)(unsafe.Add(a, uint32(b)))
		if x == f {
			k = w
			l = f
		} else {
			af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
			g = ag
			h = af + w
			y = x
			for {
				z = 1
				A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				if A&z != 0 {
					B = z
				} else {
					B = A & 2
				}
				*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(B)
				C = 1
				D = y + -1
				if D != 0 {
					g = g + C
					h = h + C
					y = D
					continue
				}
				break
				break
			}
			E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			F = *(*int32)(unsafe.Add(a, uint32(b)))
			if F == 0 {
				k = E
				l = f
			} else {
				ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				ai = *(*int32)(unsafe.Add(a, uint32(l1)))
				aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
				i = E
				j = aj
				G = F
				d = ah + ai<<2
				for {
					ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					if ak&8 == 0 {
						H = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(d))) = i
						al = *(*int32)(unsafe.Add(a, uint32(l1)))
						*(*int32)(unsafe.Add(a, uint32(l1))) = al + 1
						H = d + 4
					}
					I = 1
					J = G + -1
					if J != 0 {
						i = i + I
						j = j + I
						G = J
						d = H
						continue
					}
					break
					break
				}
				am = *(*int32)(unsafe.Add(a, uint32(b)))
				an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				k = an
				l = am
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k + l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28)+88)))
	if ao == 0 {
	} else {
		c = l0 + 92
		ap = *(*int32)(unsafe.Add(a, uint32(c)))
		K = ap << 3
		if K == 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			as = *(*int32)(unsafe.Add(a, uint32(c)+8))
			base.MemoryCopy(m, aq+ar<<3, as, K)
		}
		L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = 0
		N = *(*int32)(unsafe.Add(a, uint32(c)))
		if N == n {
			s = L
			t = n
		} else {
			at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			au = *(*int32)(unsafe.Add(a, uint32(c)+12))
			o = au
			p = at + L
			O = N
			for {
				P = 1
				Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
				if Q&P != 0 {
					R = P
				} else {
					R = Q & 2
				}
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
				S = 1
				T = O + -1
				if T != 0 {
					o = o + S
					p = p + S
					O = T
					continue
				}
				break
				break
			}
			U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			V = *(*int32)(unsafe.Add(a, uint32(c)))
			if V == 0 {
				s = U
				t = n
			} else {
				av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				aw = *(*int32)(unsafe.Add(a, uint32(l1)))
				ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
				q = U
				r = ax
				W = V
				e = av + aw<<2
				for {
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
					if ay&8 == 0 {
						X = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						az = *(*int32)(unsafe.Add(a, uint32(l1)))
						*(*int32)(unsafe.Add(a, uint32(l1))) = az + 1
						X = e + 4
					}
					Y = 1
					Z = W + -1
					if Z != 0 {
						q = q + Y
						r = r + Y
						W = Z
						e = X
						continue
					}
					break
					break
				}
				aA = *(*int32)(unsafe.Add(a, uint32(c)))
				aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				s = aB
				t = aA
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s + t
	}
	return
}
func Fn25372(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4575657221408423936
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1065353216
	return
}
func Fn25380(m *base.Module, l0 float32, l1 float32, l2 float32, l3 float32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var a int32
	a = Fn25381(m, 0, l4, l5, l6, l7)
	b = m.M
	*(*float32)(unsafe.Add(b, uint32(a)+60)) = l3
	*(*float32)(unsafe.Add(b, uint32(a)+56)) = l2
	*(*float32)(unsafe.Add(b, uint32(a)+52)) = l1
	*(*float32)(unsafe.Add(b, uint32(a)+48)) = l0
	return a
}
func Fn25383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	}
	return l0
}
func Fn25385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
}
func Fn25388(m *base.Module) int32 {
	a := m.M
	var d, e, b int32
	var c int64
	d = Fn84(m, 52, 4)
	a = m.M
	if d == 0 {
		e = 0
		*(*int32)(unsafe.Add(a, _consts[1])) = 48
		b = e
	} else {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(36))<<5 | 4
		b = d + 16
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	return b
}
func Fn25389(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h, i int64
	if l0 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c + -1
		if c != 1 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			if b == 0 {
			} else {
				h = *(*int64)(unsafe.Add(a, uint32(b+-8)))
				d = base.I32_wrap_i64(h)
				e = int32(1) << (uint(d) % 32)
				Fn86(m, b-e, int32(int64(e)+int64(base.I32_wrap_i64(int64(uint64(h)>>5)))), d)
				a = m.M
			}
			if l0 == 0 {
			} else {
				i = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
				f = base.I32_wrap_i64(i)
				g = int32(1) << (uint(f) % 32)
				Fn86(m, l0-g, int32(int64(g)+int64(base.I32_wrap_i64(int64(uint64(i)>>5)))), f)
				a = m.M
			}
		}
	}
	return
}
func Fn25390(m *base.Module, l0 int32, l1 float32, l2 float32) {
	a := m.M
	var f, c, g, d, n, h, b, o, i, p, j, k, e, q, r, l int32
	var s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = 2
	g = f + c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < g {
		if d != 0 {
			h = d
		} else {
			h = 8
		}
		b = h
		for {
			if b < g {
				b = b << 1
				continue
			}
			break
			break
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = Fn89(m, o, b<<3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		j = p
		k = i
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		j = f
		k = n
	}
	e = k + j<<3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q + c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
	l = e + 8
	*(*float32)(unsafe.Add(a, uint32(l)+4)) = l2
	*(*float32)(unsafe.Add(a, uint32(l))) = l1
	*(*float32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*float32)(unsafe.Add(a, uint32(l0)+16)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + 1
	return
}
func Fn25394(m *base.Module, l0 int32) {
	a := m.M
	var l, f, c, g, d, n, h, b, o, i, p, j, k, e, q, r int32
	var s int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		c = 2
		g = f + c
		d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if d < g {
			if d != 0 {
				h = d
			} else {
				h = 8
			}
			b = h
			for {
				if b < g {
					b = b << 1
					continue
				}
				break
				break
			}
			o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			i = Fn89(m, o, b<<3)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
			p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			j = p
			k = i
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			j = f
			k = n
		}
		e = k + j<<3
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(e))) = 3
		q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q + c
		r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
		s = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(e+8))) = s
	}
	return
}
func Fn25396(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	return
}
func Fn25406(m *base.Module, l0 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4294967296
	return
}
func Fn25407(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return
}
func Fn25416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, g, h, f, i int32
	d = 0
	if uint32(l0+-32768) < 4294934529 {
		c = d
	} else {
		if uint32(l1+-32768) < 4294934529 {
			c = d
		} else {
			e = l0 << 2
			b = Fn83(m, e*l1+20)
			a = m.M
			if b == 0 {
				c = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
				*(*int32)(unsafe.Add(a, uint32(b))) = 1
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
				c = b
			}
		}
	}
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = *(*int32)(unsafe.Add(a, uint32(c)+8))
		f = g * h
		if f == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+16))
			base.MemoryFill(m, i, int32(0), f)
		}
	}
	return c
}
func Fn25420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, c, b, E, l, n, o, g, h, p, d, q, i, e, r int32
	var s, t, j, F, G, H, u, v, w, x, y, z, A, B, C int32
	var D int64
	f = 0
	if uint32(l1+-32768) < 4294934529 {
		b = f
	} else {
		if uint32(l2+-32768) < 4294934529 {
			b = f
		} else {
			k = l1 << 2
			c = Fn83(m, k*l2+20)
			a = m.M
			if c == 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
				*(*int32)(unsafe.Add(a, uint32(c))) = 1
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 20
				b = c
			}
		}
	}
	if b == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(b)+16))
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if n < 1 {
		} else {
			g = E
			h = l0
			p = 0
			for {
				if l < 1 {
				} else {
					d = h
					q = l
					i = g
					for {
						e = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
						if e != 0 {
							r = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
							s = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
							t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
							if e == 255 {
								u = r
								v = s
								w = t
							} else {
								j = 255
								F = base.I32_div_u_s(r*e, j)
								G = base.I32_div_u_s(s*e, j)
								H = base.I32_div_u_s(t*e, j)
								u = F
								v = G
								w = H
							}
							x = w<<16 | e<<24 | v<<8 | u
						} else {
							x = 0
						}
						*(*int32)(unsafe.Add(a, uint32(i))) = x
						y = 4
						z = q + -1
						if z != 0 {
							d = d + y
							q = z
							i = i + y
							continue
						}
						break
						break
					}
				}
				A = p + 1
				if A != n {
					g = g + o
					h = h + o
					p = A
					continue
				}
				break
				break
			}
		}
	}
	if l0 == 0 {
	} else {
		D = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
		B = base.I32_wrap_i64(D)
		C = int32(1) << (uint(B) % 32)
		Fn86(m, l0-C, int32(int64(C)+int64(base.I32_wrap_i64(int64(uint64(D)>>5)))), B)
		a = m.M
	}
	return b
}
func Fn25423(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	}
	return l0
}
func Fn25424(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	var e int64
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + -1
		if b != 1 {
		} else {
			if l0 == 0 {
			} else {
				e = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
				c = base.I32_wrap_i64(e)
				d = int32(1) << (uint(c) % 32)
				Fn86(m, l0-d, int32(int64(d)+int64(base.I32_wrap_i64(int64(uint64(e)>>5)))), c)
				a = m.M
			}
		}
	}
	return
}
func Fn25431(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h int32
	a = Fn25430(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn25430(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn25430(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn25430(m, l0)
	h = m.ExcPending
	if h == 0 {
		return e<<8 | g | (c<<16 | a<<24)
	}
a:
	return 0
}
func Fn25459(m *base.Module, l0 int32) int32 {
	var a, b, c, d int32
	a = Fn25430(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn25430(m, l0)
	d = m.ExcPending
	if d == 0 {
		return a<<8 | c
	}
a:
	return 0
}
func Fn25483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var b, k, c, d, l, e, h, n, a, i, f, o, j int32
	b = 0
	if l1|l0 < b {
		a = b
		goto a
	}
	if l1 == 0 {
		goto b
	}
	k = base.I32_div_u_s(int32(2147483647), l1)
	if k < l0 {
		a = b
		goto a
	}
b:
	c = 0
	d = l1 * l0
	if l2|d < c {
		a = c
		goto a
	}
	if l2 == 0 {
		goto c
	}
	l = base.I32_div_u_s(int32(2147483647), l2)
	if l < d {
		a = c
		goto a
	}
c:
	e = 0
	h = d * l2
	if l3|h < e {
		a = e
		goto a
	}
	if l3 == 0 {
		goto d
	}
	n = base.I32_div_u_s(int32(2147483647), l3)
	if n < h {
		a = e
		goto a
	}
d:
	a = 1
a:
	if a == 0 {
		return 0
	}
	i = l1 * l0 * l2 * l3
	f = Fn84(m, i+16, 4)
	g = m.M
	if f == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(g, uint32(f)+8)) = base.I64_extend_i32_u(i)<<5 | 4
	j = f + 16
f:
	return j
e:
	o = 0
	*(*int32)(unsafe.Add(g, _consts[1])) = 48
	j = o
	goto f
}
func Fn25492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b int32
	a = Fn25493(m, l0, l1, l2, l3, l4, 1, 0, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn25496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, f, c, k, g, b, l, d, n, h, i, o, p int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = e + l1
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) < uint32(f) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = e
	i = k
c:
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, i+h, l0, l1)
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o + l1
a:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	return base.B2i32(p == 0)
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = 1
	goto a
b:
	if c != 0 {
		goto f
	}
	g = 65536
g:
	b = g
h:
	if uint32(b) < uint32(f) {
		b = b << 1
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Fn89(m, l, b)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = n
	i = d
	goto c
f:
	g = c
	goto g
}
func Fn25497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b int32
	a = Fn25493(m, l0, l1, l2, l3, l4, 0, 1, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn25499(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = 0
	if l0 < a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, _consts[1246]))
		if d <= l0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0*12)+uint32(_consts[1247])))
			b = e
		}
	}
	return b
}
func Fn25503(m *base.Module) {
	a := m.M
	var g, b, c, d, e int32
	var f int64
	g = 0
	b = *(*int32)(unsafe.Add(a, _consts[933]))
	if b == g {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b+-8)))
		c = base.I32_wrap_i64(f)
		d = int32(1) << (uint(c) % 32)
		Fn86(m, b-d, int32(int64(d)+int64(base.I32_wrap_i64(int64(uint64(f)>>5)))), c)
		a = m.M
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[934])) = e
	*(*int32)(unsafe.Add(a, _consts[933])) = e
	return
}
func Fn25509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		d = *(*int32)(unsafe.Add(a, uint32(c)+44))
		e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, c, b)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		return e
	}
	return 0
}
func Fn25510(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if a != 0 {
		b = a
		goto a
	}
	d = Fn25511(m, l0)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn25514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c int32
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = Fn25513(m, d, e, l0)
		a = m.M
		if b != 0 {
			c = b
		} else {
			c = l0
		}
		return c
	}
	return l0
}
func Fn25517(m *base.Module) float64 {
	var a int64
	a = Fn74(m, 82491264)
	return base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(a)>>33))), float64(4.656612873077393e-10))
}
func Fn25522(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		d = b
		goto a
	}
	c = Fn1941(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = c
a:
	return d
b:
	return 0
}
func Fn25532(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[1248])))
	if l1 != 0 {
		b = a + 86400
	} else {
		b = a
	}
	if 1 < l0 {
		c = b
	} else {
		c = a
	}
	return c
}
func Fn25547(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, _consts[1249]))
	return base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i64_s(l0-a), float64(1000)))
}
func Fn25551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	if uint32(l1) < 21 {
		b = int32(*(*int16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[1250]))))
		return b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	return -1
}
func Fn25555(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c int32
	b = Fn84(m, 26, 4)
	a = m.M
	if b == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, _consts[1])) = 48
		c = d
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(10))<<5 | 4
		c = b + 16
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 31525665550630959
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return 4
}
func Fn25558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, h, b, e, i, d, v, j, k, l, f, w, x, g int32
	var n, o, y, z, A, p, q, r int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn25616(m, l0, l1)
	a = m.M
	h = 1
	b = Fn83(m, u+h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 < h {
		f = b
		goto a
	}
	e = l0
	i = l1
	d = b
b:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	j = Fn25611(m, d, v, c+8)
	a = m.M
	if j == -1 {
		f = d
		goto a
	}
	k = d + j
	l = i + -1
	if l != 0 {
		e = e + 2
		i = l
		d = k
		goto b
	}
	f = k
a:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	m.G0 = c + 16
	x = m.G0
	g = x - 16
	m.G0 = g
	n = Fn25109(m, b, g+12, 89449876, 89449880, 1)
	a = m.M
	o = -1
	if n != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	p = o
d:
	m.G0 = g + 16
	if b == 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	q = base.I32_wrap_i64(s)
	r = int32(1) << (uint(q) % 32)
	Fn86(m, b-r, int32(int64(r)+int64(base.I32_wrap_i64(int64(uint64(s)>>5)))), q)
	a = m.M
e:
	return base.B2i32(p == 0)
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1238]))
	A = Fn25096(m, n, z, 4, y)
	a = m.M
	p = A
	goto d
}
func Fn25563(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	var a, b, c, d int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = base.B2i32(l1 == 1)
	}
	c = Fn25284(m, base.I32_wrap_i64(l0), l2, b)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.B2i32(c == 0)
}
func Fn25565(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	a = Fn25290(m, l1+l2, 1, l3, base.I32_wrap_i64(l0))
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn25571(m *base.Module) {
	var a int32
	Fn25594(m, 82483864)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn25592(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = Fn25591(m, l0, 86959352)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn25604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn25608(m *base.Module, l0 int32) int32 {
	var a, b, c, d int32
	a = Fn25510(m, 82575928)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn22907(m, a, l0)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn25609(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = Fn22907(m, 82491784, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn25610(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = Fn22911(m, 82575928)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0
	return a
}
func Fn25626(m *base.Module) int32 {
	d := m.M
	var a, b, e, c int32
	a = 0
	b = *(*int32)(unsafe.Add(d, _consts[1251]))
	if b == a {
		c = a
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(b)))
		c = e
	}
	return c
}
func Fn25627(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[1251]))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	return
}
func Fn25635(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = 0
	for {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
		if b != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
