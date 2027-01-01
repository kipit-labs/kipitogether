# kipitogether roadmap

Plan a trip with friends in one place: the days, the hikes, the tickets, the money, the photos.

**Status: version 1 is built, waiting for its first real trip.** The order can change after each real trip.
How it works is in [docs/design.md](docs/design.md).

## Rules

1. **Everyday actions stay here.** Adding a photo, a ticket or an expense never sends you to another app. The other apps store it, and open only for the details.
2. **Each thing has one owner.** Nothing is copied, so nothing gets out of step.
3. **Every app still works alone.** If one is down or not installed, its part is missing here and the rest works.
4. **A link never gives more than it says.** What a person can't open in an app, they don't see here either.
5. **Phone and desktop alike.**
6. **One step at a time.** Each version is used on a real trip before the next one.

| What | Owner |
|---|---|
| People, spaces, roles | kipitid |
| Days, events, ideas, polls, to-dos, guests | kipitogether |
| Expenses, budget, receipts | kipitspend |
| Papers, tickets, photos, videos | kipitdocs |
| Hikes, tracks | kipitrek |
| Messages | kipitchat |

Each app gives the same four facts about what it shares: its **time**, **place**, **people** and **space**. The hike with its photos, the recap and the map are all built from them.

## Before the first version

- [x] kipitdocs: record who added each file. Files added before this will never have a name.
- [x] kipitid: shared spaces, sent to the apps the way people and friends are. Removing someone cuts their access everywhere, even in an app that was off at the time.

## 1. Plan a real trip

The test: friends use it for one trip without needing an explanation. Everyone has a kipit account.

- [x] Create a trip, with or without dates
- [x] Add friends from kipitid
- [x] Polls: date (yes, maybe, no) and yes / no. Closing a date poll sets the trip's dates
- [x] Day plan, and ideas to drag onto a day
- [x] To-dos with a person and a date
- [x] "For you": what I have to do and answer
- [x] Today: what is now, what is next. Readable without signal
- [x] Notifications: a changed time, a nudge to who hasn't answered
- [x] Calendar link for Google and Apple

## 2. Money and tickets

- [x] kipitid: let an app ask another one for something as the person using it, with a security review
- [x] kipitspend and kipitdocs: take their shared spaces from kipitid
- [x] Budget and "Add expense" inside the trip (kipitspend)
- [x] Drop in a ticket: it is read, checked by a person, and becomes an event (kipitdocs)
- [x] One button for any photo: a receipt becomes an expense, a ticket an event, anything else is kept
- [x] Attach a planned hike to a day (kipitrek)

## 3. Photos and the hike

- [x] Add many photos at once from the trip; kipitdocs stores them
- [x] Album with who added what, and a like on a photo (the recap picks the most liked)
- [ ] iPhone photos (HEIC)
- [x] The hike with its photos: each is placed on the track by the time it was taken, without GPS
- [x] Move a person's photos by an hour or more, for a camera with the wrong clock
- [x] Photos and their places hidden from guests
- [ ] Places removed from shared downloads
- [x] Videos in the album: kept as they are, with uploads that can resume
- [x] Videos on the hike and in the recap

## 4. Recap

- [x] End of a trip: a few full-screen cards (distance, best photo, who did what, total cost)
- [x] Share it as a picture, without costs or places unless chosen
- [x] Plan another trip from this one
- [ ] New Year: the same cards for the whole year

## 5. Trips in the chat

- [x] kipitogether says a trip or a hike in a few words to the app asking as a person
- [x] kipitchat: a link to a trip or a hike shows as a card, to those in the trip only
- [x] kipitogether gives a poll to an app asking as a person, and takes their answers
- [x] kipitchat: answer a poll there
- [x] kipitogether says which trips a person may add to, and the space each is
- [x] kipitchat: put a photo sent there in the trip's album

## Later, if missed

- [ ] An event with its own time zone, for a flight
- [ ] Open a closed poll again
- [x] Guest link, no account: see the plan, vote, tick to-dos. It expires, and can be cancelled. Guests look different
      from members, and can be removed with their votes
- [ ] A guest who makes an account keeps their votes
- [ ] Drawing board in a trip, such as [Excalidraw](https://github.com/excalidraw/excalidraw): one person at a time first, live together after
- [ ] Choice polls (which hut?)
- [ ] Packing lists
- [ ] Expenses made without signal, sent later
- [ ] Weather warning before a hike
- [ ] Photo map of all trips
- [ ] "A year ago today"
- [ ] AI agents (MCP)
- [ ] Everyday life: family calendar, repeating events, chores

## Not planned

Booking, flight tracking, two-way Google Calendar sync, its own chat or accounting, replacing Google Photos.

## Still open

- The questions at the end of [docs/design.md](docs/design.md).
- How does the board open fast on a phone? Excalidraw is large, so it must load only when used.
