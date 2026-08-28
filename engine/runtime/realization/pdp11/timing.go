package pdp11

// instructionTiming is a provider-private transcription of the existing
// Experiment-005 DEC Appendix-C metadata. It is deliberately not part of CPU
// correctness: execution never waits for these values, and an instruction with
// no published value simply returns known=false.
type instructionTiming struct {
	ns     uint32
	cycles uint8
	known  bool
}

func srcTiming(mode uint16) (uint32, uint8) {
	switch mode {
	case 0:
		return 0, 0
	case 1:
		return 780, 1
	case 2:
		return 840, 1
	case 3:
		return 1740, 2
	case 4:
		return 840, 1
	case 5:
		return 1740, 2
	case 6:
		return 1460, 2
	case 7:
		return 2360, 3
	}
	return 0, 0
}

func dstTiming(mode uint16, high bool) (uint32, uint8) {
	var ns uint32
	switch mode {
	case 0:
		return 0, 0
	case 1:
		ns = 780
	case 2:
		ns = 840
	case 3:
		ns = 1740
	case 4:
		ns = 840
	case 5:
		ns = 1740
	case 6:
		ns = 1460
	case 7:
		ns = 2360
	}
	if high {
		switch mode {
		case 1, 2, 4:
			ns = 900
		case 3, 5:
			ns = 1800
		case 6:
			ns = 1740
		case 7:
			ns = 2640
		}
	}
	_, cycles := srcTiming(mode)
	return ns, cycles
}

func doubleTiming(ir uint16) instructionTiming {
	major := ir >> 12
	srcMode := (ir >> 9) & 7
	dstMode := (ir >> 3) & 7
	byteOp := major >= 9 && major <= 13
	srcNS, srcCycles := srcTiming(srcMode)
	if major == 1 || major == 9 { // MOV/MOVB
		var efNS uint32
		var efCycles uint8
		switch dstMode {
		case 0:
			if srcMode == 0 {
				efNS = 900
			} else {
				efNS = 1460
			}
		case 1, 2, 4:
			efNS, efCycles = 2420, 2
		case 3, 5:
			efNS, efCycles = 3180, 3
		case 6:
			if srcMode == 0 {
				efNS = 2840
			} else {
				efNS = 3180
			}
			efCycles = 3
		case 7:
			if srcMode == 0 {
				efNS = 3680
			} else {
				efNS = 4020
			}
			efCycles = 4
		}
		if byteOp {
			switch dstMode {
			case 0:
				efNS = 1800
			case 1, 2, 4:
				efNS = 2560
			case 3, 5:
				efNS = 3320
			case 6:
				efNS = 2980
				if srcMode != 0 {
					efNS = 3320
				}
			case 7:
				efNS = 3820
				if srcMode != 0 {
					efNS = 4160
				}
			}
		}
		return instructionTiming{ns: srcNS + efNS, cycles: srcCycles + efCycles, known: true}
	}

	highDst := (major == 2 || major == 3 || major == 4 || major == 5 || major == 6 || major == 12 || major == 13 || major == 14) && srcMode == 0
	dstNS, dstCycles := dstTiming(dstMode, highDst)
	var efNS uint32
	var efCycles uint8
	if dstMode == 0 {
		if srcMode == 0 {
			efNS = 990
		} else {
			efNS = 1600
		}
		efCycles = 1
	} else {
		if major == 14 {
			efNS = 1900
		} else {
			efNS = 1760
		}
		efCycles = 2
	}
	return instructionTiming{ns: srcNS + dstNS + efNS, cycles: srcCycles + dstCycles + efCycles, known: true}
}

func singleTiming(ir uint16) instructionTiming {
	mode := (ir >> 3) & 7
	byteOp := ir&0100000 != 0
	base := ir & 0177700
	if byteOp {
		base -= 0100000
	}
	opcode := base / 0000100
	dstNS, cycles := dstTiming(mode, false)
	ef := uint32(990)
	if opcode == 0060 || opcode == 0062 {
		ef = 1250
	}
	if opcode == 0067 {
		ef = 900
	}
	if mode != 0 {
		if opcode == 0060 || opcode == 0062 {
			ef = 2060
		} else {
			ef = 1770
		}
		cycles += 2
	} else {
		cycles++
	}
	if byteOp && (opcode == 0060 || opcode == 0062) {
		ef += 140
	}
	return instructionTiming{ns: dstNS + ef, cycles: cycles, known: true}
}

func eisTiming(ir, source uint16) instructionTiming {
	op := (ir >> 9) & 0177
	mode := (ir >> 3) & 7
	addressNS, cycles := srcTiming(mode)
	cycles++
	switch op {
	case 56:
		return instructionTiming{ns: 9500 + addressNS, cycles: cycles, known: true}
	case 57:
		return instructionTiming{ns: 10500 + addressNS, cycles: cycles, known: true}
	case 58, 59:
		count := int(source & 077)
		if count >= 32 {
			count -= 64
		}
		if count < 0 {
			count = -count
		}
		base := uint32(3400)
		if op == 59 {
			base = 3800
		}
		return instructionTiming{ns: base + addressNS + uint32(300*count), cycles: cycles, known: true}
	}
	return instructionTiming{}
}

func nominalInstructionTiming(ir uint16, branchTaken bool, eisSource uint16, eisValid bool) instructionTiming {
	major := ir >> 12
	if (major >= 1 && major <= 6) || (major >= 9 && major <= 14) {
		return doubleTiming(ir)
	}
	base10 := ir & 0177700
	base8 := ir & 0177400
	if major == 7 {
		if ir >= 0070000 && ir < 0074000 {
			if eisValid {
				return eisTiming(ir, eisSource)
			}
			return instructionTiming{}
		}
		if ir&0177000 == 0077000 { // SOB
			if branchTaken {
				return instructionTiming{ns: 2360, cycles: 1, known: true}
			}
			return instructionTiming{ns: 2040, cycles: 1, known: true}
		}
		return instructionTiming{}
	}
	if major == 0 {
		if (base10 >= 0005000 && base10 < 0006400) || base10 == 0006700 {
			return singleTiming(ir)
		}
		if base8 >= 0000400 && base8 < 0004000 { // branch
			if branchTaken {
				return instructionTiming{ns: 1760, cycles: 1, known: true}
			}
			return instructionTiming{ns: 1400, cycles: 1, known: true}
		}
		if ir&0177700 == 0000100 { // JMP
			m := (ir >> 3) & 7
			times := [8]uint32{0, 1800, 2100, 2300, 1900, 2300, 2360, 2920}
			cycles := [8]uint8{0, 1, 1, 2, 1, 2, 2, 3}
			return instructionTiming{ns: times[m], cycles: cycles[m], known: true}
		}
		if ir&0177000 == 0004000 { // JSR
			m := (ir >> 3) & 7
			times := [8]uint32{0, 2940, 3240, 3440, 3040, 3440, 3500, 4060}
			cycles := [8]uint8{0, 2, 2, 3, 2, 3, 3, 4}
			return instructionTiming{ns: times[m], cycles: cycles[m], known: true}
		}
		if ir&0177770 == 0000200 { // RTS
			return instructionTiming{ns: 2420, cycles: 2, known: true}
		}
		if base10 == 0000300 { // SWAB
			return singleTiming(ir)
		}
		if base10 == 0006400 { // MARK
			return instructionTiming{ns: 2560, cycles: 2, known: true}
		}
		if base10 == 0006500 || base10 == 0006600 { // MFPI/MTPI
			if base10 == 0006500 {
				return instructionTiming{ns: 3740, cycles: 2, known: true}
			}
			return instructionTiming{ns: 3680, cycles: 2, known: true}
		}
		if ir >= 0000240 && ir < 0000300 { // condition codes
			if ir&0000020 != 0 {
				return instructionTiming{ns: 1720, cycles: 1, known: true}
			}
			return instructionTiming{ns: 2020, cycles: 1, known: true}
		}
		switch ir {
		case 0000000:
			return instructionTiming{ns: 2420, cycles: 1, known: true}
		case 0000001:
			return instructionTiming{ns: 2240, cycles: 1, known: true}
		case 0000005:
			return instructionTiming{ns: 50_000_000, cycles: 1, known: true}
		case 0000002, 0000006:
			return instructionTiming{ns: 2920, cycles: 3, known: true}
		case 0000003, 0000004:
			return instructionTiming{ns: 5800, cycles: 5, known: true}
		}
		return instructionTiming{}
	}
	if major == 8 {
		if base8 >= 0100000 && base8 < 0104000 { // branch
			if branchTaken {
				return instructionTiming{ns: 1760, cycles: 1, known: true}
			}
			return instructionTiming{ns: 1400, cycles: 1, known: true}
		}
		if ir >= 0104000 && ir < 0105000 { // EMT/TRAP
			return instructionTiming{ns: 5800, cycles: 5, known: true}
		}
		if base10 >= 0105000 && base10 < 0106400 {
			return singleTiming(ir)
		}
		if base10 == 0106500 {
			return instructionTiming{ns: 3740, cycles: 2, known: true}
		}
		if base10 == 0106600 {
			return instructionTiming{ns: 3680, cycles: 2, known: true}
		}
	}
	return instructionTiming{}
}
