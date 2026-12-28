# Places

Every place of the family with what the research knows about it, so that a descendant can go there and find it.
The points for the maps are in `places.geojson`; both files carry the same keys and are always changed together.
How place names are written in the tree: `knowledge/EVIDENCE.md` §4b.

Write in the family's language, statements marked [BELEG] [INDIZ] [ALLGEMEIN] [ZU PRÜFEN].

<!-- One section per place:

## <The place as the sources name it> (today <name, municipality, region, state>)
`id: <key> · personen: @I2@, @I3@ · linien: <surname> · status: <empty | NEBENWEG>`
What was there, what is there today, what one can photograph and check on the spot.

And its point in places.geojson (a Feature with geometry Point [longitude, latitude]):
{"type": "Feature", "geometry": {"type": "Point", "coordinates": [11.4, 51.4]},
 "properties": {"id": "<key>", "name": "<historical name>", "name_heute": "<name today, municipality>",
                "gebiet": "<district then>", "personen": ["@I2@"], "linien": ["<surname>"], "ereignisse": [],
                "status": "", "koordinaten_quelle": "<OpenStreetMap, building | address | street | centre>"}}
A point the tree has no PLAC for (a street, an archive, a camp) also carries "land" and "region".
-->
