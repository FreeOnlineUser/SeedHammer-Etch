# Etching Guide: Sodium Sulfate Electro-Etch

## Overview

Safe, fume-free electro-etching process using sodium sulfate solution.

## Equipment List

| Item | Specification | Approx Cost |
|------|---------------|-------------|
| DC Power Supply | 24V 3A | $15-25 |
| Plastic Container | ~2L, acid resistant | $5 |
| Air Pump | Fish tank pump | $8 |
| Airstone | Standard aquarium | $2 |
| Aquarium Heater | Adjustable, 50W | $10 |
| Sodium Sulfate | 500g bag | $5-10 |
| Stainless Mesh | 316L, ~10x10cm | $10 |
| Alligator Clips | With wire leads | $5 |
| Multimeter | For monitoring current | (optional) |

**Total: ~$60-75**

---

## Solution Preparation

### Recipe

```
1 liter distilled/deionized water
+ 100g sodium sulfate (Na₂SO₄)
= Saturated working solution
```

### Mixing

1. Use warm water (~40°C) for better dissolution
2. Stir until fully dissolved
3. Solution should be clear

### Sources for Sodium Sulfate

- "Salt-free water softener" pellets
- Laboratory supply (anhydrous sodium sulfate)
- Some pool chemicals
- Amazon/eBay (lab grade)

---

## Setup

```
         24V DC Supply
        (+)        (-)
         │          │
         ▼          ▼
    ┌─────────────────────┐
    │ ○ ○ ○ ○ ○ ○ ○ ○ ○ ○ │ ← Air bubbles (pump)
    │                     │
    │   ┌───────────┐     │
    │   │ SS plate  │ (+) │ ← ANODE - gets etched
    │   │ with blobs│     │
    │   └───────────┘     │
    │                     │
    │   ┌───────────┐     │
    │   │ SS mesh   │ (-) │ ← CATHODE
    │   └───────────┘     │
    │                     │
    │   ~~~~~~~~~~~~     │ ← Aquarium heater
    │ ══════════════════ │ ← Airstone
    └─────────────────────┘
```

### Electrode Spacing

- 2-5cm between plate and mesh
- Closer = faster etch, but less even
- Parallel plates for even current distribution

---

## Process Steps

### 1. Prepare Plate

- Print PLA blobs on 316L stainless plate
- Ensure blobs are firmly adhered
- Seal edges with nail polish or tape if needed

### 2. Connect Electrodes

```
CRITICAL: Polarity matters!

(+) Positive → Plate with blobs (this gets etched)
(-) Negative → Stainless mesh (this stays intact)

Wrong polarity = mesh gets destroyed, plate unharmed
```

### 3. Preheat Solution

- Set aquarium heater to 40°C
- Wait for temperature to stabilize
- Warm solution etches faster

### 4. Start Agitation

- Turn on air pump
- Gentle bubbles across surface
- Keeps fresh solution at plate

### 5. Submerge and Power On

- Lower plate into solution
- Turn on power supply
- Should see ~2-3A current flow

### 6. Monitor Progress

| Time | Check |
|------|-------|
| 5 min | Bubbles forming on plate surface |
| 10 min | Slight darkening of exposed steel |
| 15 min | Visible etch depth starting |
| 20 min | Check depth with fingernail |
| 25-30 min | Target depth usually reached |

### 7. Finish

1. Turn off power
2. Remove plate
3. Rinse thoroughly with water
4. Peel/scrape off PLA blobs
5. Clean with isopropyl alcohol

---

## Parameters

| Setting | Value | Notes |
|---------|-------|-------|
| Voltage | 24V DC | Higher = faster, more heat |
| Current | 2-3A | Monitor for consistency |
| Temperature | 40°C | Warmer = faster |
| Time | 25-30 min | For readable depth |
| Agitation | Continuous | Prevents dead spots |

### Adjusting Depth

| Want | Change |
|------|--------|
| Deeper | More time, or higher current |
| Shallower | Less time |
| Faster | Higher temp, more current |
| More even | Better agitation, larger cathode |

---

## Safety

### This Process is Safe Because

- **No chlorine gas** - sodium sulfate doesn't produce Cl₂
- **No toxic fumes** - byproduct is iron sulfate
- **Low voltage** - 24V is safe to touch (though avoid)
- **Non-hazardous waste** - iron sulfate is garden fertilizer

### Precautions

| Do | Don't |
|----|-------|
| Wear gloves | Touch electrodes while powered |
| Eye protection | Use near food prep areas |
| Ventilated area | Use damaged power supply |
| Keep dry around power | Leave unattended for long periods |

---

## Waste Disposal

### Solution

- **Fresh**: Clear, can be reused
- **Used**: Yellow/brown tint, slower etching
- **Spent**: Dark brown sludge

### Disposal Methods

| Method | Notes |
|--------|-------|
| Garden | Iron sulfate is lawn fertilizer |
| Drain | Dilute with water first, small amounts OK |
| Evaporate | Let dry, dispose solid in trash |
| Filter & reuse | Coffee filter removes particles |

### Solution Lifespan

- ~5-10 seed plates per liter before noticeably slow
- Filter between uses to extend life
- Top up with fresh sodium sulfate

---

## Troubleshooting

| Problem | Cause | Fix |
|---------|-------|-----|
| No bubbles | Bad connection | Check clips |
| Low current | Weak solution | Add more sodium sulfate |
| Uneven etch | Poor agitation | Reposition airstone |
| Blobs lifting | Too long / too hot | Reduce time/temp |
| No etching | Wrong polarity | Swap + and - |
| Dark residue | Normal | Scrub off with scotchbrite |

---

## Results

### Good Etch

- Clean edges around blobs
- Even depth across plate
- QR code scans correctly
- Text legible
- Survives scrubbing

### Depth Guide

| Depth | Feel | Durability |
|-------|------|------------|
| 0.05mm | Barely visible | May wear off |
| 0.1mm | Can feel with fingernail | Good |
| 0.2mm | Clearly tactile | Excellent |
| 0.3mm+ | Deep groove | Overkill |

Target: **0.1-0.2mm** for seed backup
