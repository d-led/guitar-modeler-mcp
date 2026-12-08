# Test fixtures

The `.prst` files in this directory are unmodified device preset files used only
as round-trip / golden-master fixtures. Only files whose source carries a
permissive licence are kept here.

| File                      | Source                                                        | License |
|---------------------------|---------------------------------------------------------------|---------|
| `factory-50s-plexi.prst`   | PRSTDecoder `examples/FactoryPresets200/01-B 50s Plexi.prst`   | MIT     |
| `factory-wild-fruit.prst`  | PRSTDecoder `examples/FactoryPresets200/02-B Wild Fruit (Wah).prst` | MIT |

Source: https://github.com/mikeliddle/PRSTDecoder (MIT License, Copyright (c) 2023 Mike)

These are Valeton GP-200 preset data files, not source code. They are included
solely to verify that our importer parses and our exporter reproduces real
device files.

A preset with a user's own footswitch and pedal wiring is not shipped: point the
reader at one of your own instead, and the wiring checks run against it:

    GP200_USER_PRESET=~/Downloads/tone.prst go test ./internal/gp200/
