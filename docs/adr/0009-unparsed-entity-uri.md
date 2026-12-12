# 0009 Identyfikatory encji nieparsowanej (`UnparsedEntityURI`)

Status: przyjęta · 2026-12-12 (zakres i sygnaturę podał właściciel)

## Kontekst

`goxsltgo` potrzebuje funkcji `unparsed-entity-uri()` z XSLT 1.0 (rekomendacja XSLT 1.0, 12.4): dla nazwy encji
nieparsowanej zadeklarowanej w DTD dokumentu źródłowego funkcja zwraca jej adres. Czytnik przy deklaracji
`<!ENTITY … SYSTEM … NDATA …>` czytał identyfikatory ([75] ExternalID) i od razu je porzucał; zostawała tylko nazwa
notacji, z której korzysta `UnparsedEntity` (typy `ENTITY` i `ENTITIES` w XSD).

## Decyzja

1. **Nowa metoda** `func (r *Reader) UnparsedEntityURI(name string) (systemID, publicID string, ok bool)`
   (wymaganie XML-032). `ok` jest prawdą tylko dla ogólnej encji nieparsowanej (zewnętrznej z NDATA), czyli
   dokładnie wtedy, gdy `UnparsedEntity(name)`. Encja parsowana (wewnętrzna albo zewnętrzna bez NDATA), encja
   parametryczna i nazwa niezadeklarowana dają `"", "", false`.
2. **Identyfikatory w postaci z deklaracji.** Systemowy nie jest rozwijany względem adresu bazowego, nie jest
   kodowany procentowo ani zmieniany w żaden inny sposób; publiczny nie jest normalizowany (4.2.2 każe
   normalizować białe znaki dopiero przy dopasowaniu identyfikatora). Gdy deklaracja nie ma PUBLIC, `publicID`
   jest pusty. Rozwinięcie względem adresu bazowego robi wywołujący: czytnik nie zna adresu dokumentu i nie ma
   dostępu do plików ani sieci (XML-015).
3. **Te same reguły co dla `UnparsedEntity`**: obowiązuje pierwsza deklaracja nazwy (4.2), a deklaracje po
   odwołaniu do encji parametrycznej, której czytnik nie czyta, nie są przetwarzane, chyba że `standalone="yes"`
   (5.1, `processDecls`). Deklaracje są znane od tokenu deklaracji typu dokumentu.
4. **Koszt.** Struktura `entity` ma dwa pola więcej (32 bajty na deklarację encji). Dokument bez deklaracji encji
   nie wykonuje żadnego nowego kodu i niczego nie alokuje. Napisy identyfikatorów powstawały już wcześniej przy
   czytaniu literałów; teraz przeżywają deklarację. Identyfikatory zapamiętujemy dla każdej encji zewnętrznej,
   także parsowanej i parametrycznej (jedno przypisanie zamiast warunku); API ich nie udostępnia.
5. **Osobna metoda, nie zmiana `UnparsedEntity`** i nie lista wszystkich encji: API czytnika tylko rośnie
   (`TestReaderAPIKeepsGoxsdgo`), a nikt dziś nie potrzebuje więcej. Lista encji z identyfikatorami i nazwą
   notacji (pozycje informacyjne [unparsed entities] z XML Infoset) może dojść później bez zmiany tej metody.
6. **Wydanie v0.6.0** (wersja minor: nowe API). Strumień tokenów i błędów się nie zmienia
   (`TestTokenStreamStable`, `TestXMLConformance` bez zmiany liczb).

## Konsekwencje

+ `goxsltgo` może zrealizować `unparsed-entity-uri()` bez własnego czytania DTD;
+ `xmltree` nie niesie DOCTYPE (`design.md`), więc identyfikatory są dostępne tylko z czytnika: kto buduje drzewo
  i potrzebuje ich później, odpytuje czytnik po tokenie DOCTYPE i przechowuje odpowiedź sam;
− zmiana kodu czytnika zeruje licznik fuzzingu K5: kampania 24 h rdzenia na `2c8bb62` nie obejmuje v0.6.0. Przed
  wydaniem przeszedł tylko przebieg sprawdzający (`FuzzReader`, 60 s, 2 procesy, 2,67 mln wykonań, bez błędu);
  pełna kampania do zlecenia na stacji po commicie wydania (`../fuzzing.md`, `../test-log.md`).
