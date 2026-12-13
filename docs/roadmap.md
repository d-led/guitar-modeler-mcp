# Roadmap

One thing left, and it is code rather than evidence: our preset holds one delay time.
What is built is described in the [README](../README.md), [recipes](recipes.md),
[Quad Cortex](quad-cortex.md) and [CLI reference](cli.md).

## The two-head delay's second time

A device that has the two-head delay stores two times: the GE200 keeps the first at
0x35E and the second at 0x360 (its editor's own field table says so), and the classic
GE150 keeps them as the JSON knobs TIME A and TIME B. Our preset carries `TimeMS`
only, so a two-head delay written today plays both heads at the first one's time, and
the GE150's TIME B - a millisecond value - has no field to land in. The work: give the
preset a second delay time, write and read it at both places, and name the model's
knobs `Time A`, `Sub A`, `Time B`, `Sub B` on the devices that have the field.
