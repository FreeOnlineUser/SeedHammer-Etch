# SeedHammer-Etch: Project Scope

## Overview

Fork of SeedHammer to create air-gapped Bitcoin seed backups by 3D printing etch-resist blobs onto stainless steel, then electro-etching.

---

## Process Flow

```
Seed Phrase Input (camera/QR)
    ↓
SeedHammer Pi Zero (air-gapped)
    ↓
USB Serial
    ↓
Ender 3 (Marlin) - prints PLA blobs on stainless plate
    ↓
Electro-etch (sodium sulfate bath)
    ↓
Peel blobs → permanent etched seed backup
```

---

## Hardware

| Component | Selection | Notes |
|-----------|-----------|-------|
| Controller | Raspberry Pi Zero (no WiFi) | Existing SeedHammer hardware |
| Camera | OV5647 Pi camera | Existing SeedHammer hardware |
| Display | WaveShare 1.3" 240x240 LCD | Existing SeedHammer hardware |
| Printer | Ender 3 V2 Neo | USB serial, no WiFi, Marlin firmware, auto bed level |
| Connection | USB serial | Air-gapped, no network |
| Steel plates | 316L stainless, ~2mm | Credit card size |

---

## Software Changes

### Keep From SeedHammer

| Module | Purpose |
|--------|---------|
| `gui/` | User interface, camera, display |
| `bip39/`, `bip32/`, etc | Seed phrase handling |
| `seedqr/` | QR encoding |
| `engrave/engrave.go` | Vector → dot rasterization (Bresenham) |
| `backup/backup.go` | Layout generation (QR + text positions) |

### Replace

| Original | New | Change |
|----------|-----|--------|
| `driver/mjolnir/` | `driver/marlin/` | Binary packets → G-code ASCII |

---

## Protocol Comparison

| Aspect | mjolnir (Hammer) | marlin (Printer) |
|--------|------------------|------------------|
| Transport | USB serial | USB serial |
| Encoding | Binary 10-byte packets | ASCII G-code lines |
| Move | `0x80` + coords | `G0 X__ Y__ F__` |
| Mark | `0x00` (strike) | `G1 E__` (extrude blob) |
| Flow control | Batch 80, wait ACK | Line by line, wait `ok` |
| Speed | `0x30` command | `F` parameter |
| Init | `0x00` + home sequence | `G28` + temp commands |

---

## Etching Process

### Equipment

| Item | Spec | Cost |
|------|------|------|
| Power supply | 24V 3A DC | ~$15-25 |
| Container | Plastic tub | ~$5 |
| Agitation | Fish tank air pump + airstone | ~$10 |
| Heater (optional) | Aquarium heater 40°C | ~$10 |
| Electrolyte | Sodium sulfate 100g/L | ~$5/kg |
| Electrodes | Stainless mesh (cathode) | ~$10 |
| Clips | Alligator clips + wire | ~$5 |

### Parameters

| Setting | Value |
|---------|-------|
| Voltage | 24V DC |
| Current | 2-3A |
| Temperature | 40°C (warm) |
| Time | 25-30 minutes |
| Agitation | Continuous air bubbles |

### Setup Diagram

```
         24V DC Supply
        (+)        (-)
         │          │
         ▼          ▼
    ┌─────────────────────┐
    │ ○ ○ ○ ○ ○ ○ ○ ○ ○ ○ │ ← Air bubbles
    │                     │
    │   ┌───────────┐     │
    │   │ SS plate  │ (+) │ ← Anode (etches)
    │   │ with blobs│     │
    │   └───────────┘     │
    │                     │
    │   ┌───────────┐     │
    │   │ SS mesh   │ (-) │ ← Cathode
    │   └───────────┘     │
    │                     │
    │ ══════════════════ │ ← Airstone
    └─────────────────────┘
      Sodium sulfate solution
      (100g/L, 40°C)
```

---

## Safety

| Aspect | Status |
|--------|--------|
| Fumes | **None** - sodium sulfate produces no chlorine |
| Byproduct | Iron sulfate (garden fertilizer) |
| Disposal | Drain/garden safe |
| Handling | Mild irritant - wash hands |

---

## Print Parameters (Tuning Required)

| Parameter | Starting Value | Notes |
|-----------|----------------|-------|
| Nozzle temp | 200°C | PLA |
| Bed temp | 0°C | Cold - steel plate |
| Z height | 0.1-0.2mm | Close for adhesion |
| Blob size | 0.3-0.5mm³ | Extrusion per dot |
| Move speed | 3000 mm/min | Between blobs |
| Extrude speed | 300 mm/min | During blob |
| Dot spacing | ~0.5mm | From engrave rasterization |

### Adhesion Considerations

- Scuff steel plate lightly (scotchbrite)
- Clean with isopropyl alcohol
- May need glue stick or hairspray
- First blob layer critical

---

## Coordinate Mapping

SeedHammer uses internal units. Need to map to mm for Marlin:

```go
const (
    // SeedHammer: 20 units per mm
    UnitsPerMM = 20.0
)

func toMM(coord image.Point) (float64, float64) {
    return float64(coord.X) / UnitsPerMM,
           float64(coord.Y) / UnitsPerMM
}
```

---

## Testing Plan

1. **Serial comms** - Pi Zero talks to Ender, send `G28`, confirm `ok`
2. **Single blob** - Print one dot, verify adhesion to steel
3. **Blob grid** - Print 10x10 grid, check spacing/adhesion
4. **Small QR** - Print minimal QR, test etch
5. **Full plate** - Complete seed phrase backup
6. **Etch timing** - Dial in depth vs time
7. **Scan test** - Verify etched QR reads correctly

---

## Open Questions

| Question | Options |
|----------|---------|
| Blob adhesion on cold steel? | Glue stick, scuffing, heated bed? |
| Optimal blob size? | Test range 0.2-0.5mm |
| PLA vs PETG for resist? | PLA easier, PETG more chemical resistant |
| Plate positioning jig? | Print alignment fixture? |
| Bed leveling with steel plate? | Manual vs auto probe? |

---

## Security Model

| Aspect | Approach |
|--------|----------|
| Air-gap | Pi Zero (no WiFi) + USB only printer |
| No network | Ender 3 has no WiFi stock |
| No storage | Seed in RAM only, wiped on power off |
| Auditable | Open source firmware (Marlin), open source controller (SeedHammer) |
| Physical | Etched steel survives fire/flood/time |

---

## Resources

| Resource | URL |
|----------|-----|
| SeedHammer repo | https://github.com/seedhammer/seedhammer |
| SeedHammer hardware | https://github.com/seedhammer/hardware |
| Marlin G-code reference | https://marlinfw.org/meta/gcode/ |
| Ender 3 V2 Neo | https://www.creality.com |
