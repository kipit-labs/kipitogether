import type { Language } from "@/i18n";

/** What the demo's trips are made of: a weekend that is on, its second day today, and one still looking for dates. */
const en = {
  weekend: "Belledonne weekend",
  /** day, starts, ends, title, note, place */
  events: [
    [1, "17:10", "19:45", "Train to Grenoble", "4 seats, coach 7", "Gare de Grenoble"],
    [1, "20:30", "", "Dinner in town", "Tom picks the place", ""],
    [1, "22:30", "", "Gîte les Airelles", "Door code in the booking", ""],
    [2, "07:30", "08:20", "Bus to the trailhead", "Stop: Place du Marché", ""],
    [2, "09:00", "", "Hike to Lac du Merle", "14.2 km, 1,050 m up, about 6 h", ""],
    [2, "13:00", "", "Picnic at the lake", "Léa brings the cheese", ""],
    [2, "17:00", "", "Refuge du Merle", "Dinner at 19:00", ""],
    [3, "09:00", "", "Hike down by the ridge", "9.8 km, 320 m up", ""],
    [3, "14:30", "", "Bus to Grenoble", "Last one at 16:00", ""],
  ],
  /** title, who wants it */
  ideas: [
    ["Swim in the lake", ["alex", "lea", "tom"]],
    ["Visit the cheese farm", ["lea", "ines"]],
    ["Stop at the old mill", ["tom"]],
  ],
  /** text, who, days from today, done */
  todos: [
    ["Book the hut", "lea", -12, true],
    ["Buy the train tickets", "alex", -9, true],
    ["Buy a gas canister", "tom", -1, true],
    ["Check the bus times", "alex", 1, false],
    ["Send everyone the photos", "", 5, false],
  ],
  /** text, whether it is shared, who brings it, who has it packed */
  packing: [
    ["Tent for three", true, "tom", "tom"],
    ["Stove and gas", true, "alex"],
    ["Water filter", true, ""],
    ["Sleeping bag", false, "", "alex", "lea", "tom"],
    ["Head torch", false, "", "lea"],
    ["Rain jacket", false, ""],
  ] as [string, boolean, string, ...string[]][],
  sunrise: "Up at 5:00 tomorrow for the sunrise?",
  whichWeekend: "Which weekend?",
  lisbon: "Lisbon in spring",
  lisbonDates: "When can you make it?",
  lisbonStay: "Where do we stay?",
  lisbonStays: ["A flat in Alfama", "A hostel in Baixa", "A guesthouse in Graça"],
  lisbonIdeas: [
    ["Tram 28, early", ["alex", "lea"]],
    ["A day by the sea in Cascais", ["lea"]],
  ],
  lisbonTodo: "Compare the flights",
};

type DemoTexts = { [K in keyof typeof en]: (typeof en)[K] };

const fr: DemoTexts = {
  weekend: "Week-end en Belledonne",
  events: [
    [1, "17:10", "19:45", "Train pour Grenoble", "4 places, voiture 7", "Gare de Grenoble"],
    [1, "20:30", "", "Dîner en ville", "Tom choisit l'endroit", ""],
    [1, "22:30", "", "Gîte les Airelles", "Code de la porte dans la réservation", ""],
    [2, "07:30", "08:20", "Bus jusqu'au départ du sentier", "Arrêt : Place du Marché", ""],
    [2, "09:00", "", "Rando jusqu'au lac du Merle", "14,2 km, 1 050 m de montée, environ 6 h", ""],
    [2, "13:00", "", "Pique-nique au lac", "Léa apporte le fromage", ""],
    [2, "17:00", "", "Refuge du Merle", "Dîner à 19 h", ""],
    [3, "09:00", "", "Descente par la crête", "9,8 km, 320 m de montée", ""],
    [3, "14:30", "", "Bus pour Grenoble", "Le dernier est à 16 h", ""],
  ],
  ideas: [
    ["Se baigner dans le lac", ["alex", "lea", "tom"]],
    ["Visiter la fromagerie", ["lea", "ines"]],
    ["S'arrêter au vieux moulin", ["tom"]],
  ],
  todos: [
    ["Réserver le refuge", "lea", -12, true],
    ["Acheter les billets de train", "alex", -9, true],
    ["Acheter une cartouche de gaz", "tom", -1, true],
    ["Vérifier les horaires du bus", "alex", 1, false],
    ["Envoyer les photos à tout le monde", "", 5, false],
  ],
  packing: [
    ["Tente trois places", true, "tom", "tom"],
    ["Réchaud et gaz", true, "alex"],
    ["Filtre à eau", true, ""],
    ["Sac de couchage", false, "", "alex", "lea", "tom"],
    ["Lampe frontale", false, "", "lea"],
    ["Veste de pluie", false, ""],
  ],
  sunrise: "Debout à 5 h demain pour le lever du soleil ?",
  whichWeekend: "Quel week-end ?",
  lisbon: "Lisbonne au printemps",
  lisbonDates: "Quand êtes-vous libres ?",
  lisbonStay: "Où dort-on ?",
  lisbonStays: ["Un appartement à Alfama", "Une auberge de jeunesse à Baixa", "Une maison d'hôtes à Graça"],
  lisbonIdeas: [
    ["Le tram 28, tôt le matin", ["alex", "lea"]],
    ["Une journée à la mer, à Cascais", ["lea"]],
  ],
  lisbonTodo: "Comparer les vols",
};

export const texts: Record<Language, DemoTexts> = { en, fr };
