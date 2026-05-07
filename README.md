# Aufgaben zu Baumstrukturen

## Binäre Suchbäume mit Integer-Werten

Die Packages `binsearchtree_int` und `bintree_int` implementieren binäre Suchbäume,
wie sie bereits in der vorherigen Version dieses Übungs-Repos behandelt wurden.
Es gibt hier allerdings kleinere Änderungen, umd die Implementierung von AVL-Bäumen zu erleichtern.
In diesen beiden Paketen gibt es keine Übungsaufgaben, sie sind bereits fertig.

## AVL-Bäume mit Integer-Werten

Das Package `avltree_int` enthält die Implementierung eines AVL-Baums.

Diese Implementierung baut auf dem binären Suchbaum auf, erweitert diese aber um
die Rotationen, die bei AVL-Bäumen notwendig sind, um die Balance zu gewährleisten.

## Zusatzaufgabe: Optimierung

Bei den AVL-Bäumen, wie sie hier umgesetzt sind, wird die Höhe eines Teilbaums bei
jedem Zugriff auf ein Element neu berechnet.
Dies ist sehr ineffizient, da die Berechnung der Höhe eines Teilbaums eine Laufzeit von
O(n) hat. Ein Einfügen in O(log n) ist damit nicht möglich.
Um dies zu beheben, kann man die Höhe in jedem Element speichern und bei jeder Änderung
des Baums aktualisieren. Diese Änderung müsste aber bereits im Package `bintree_int`
vorgenommen oder zumindest dort vorbereitet werden.
Überlegen Sie sich eine Umsetzung, die dies ermöglicht.

## Zusatzaufgabe: AVL-Bäume mit anderen Value-Typen und/oder Daten

Die bisherigen Umsetzungen der Bäume sind mit Zahlen als Werte-Typen realisiert.
Praktisch relevante Bäume sollten aber auch mit anderen Typen arbeiten können.
Kopieren Sie die Baum-Implementierungen und passen sie sie so an, dass sie
bspw. mit Strings statt Zahlen arbeiten.
Eine völlige Verallgemeinerung wäre z.B. mittels _Generics_ oder _Interfaces_ möglich.
