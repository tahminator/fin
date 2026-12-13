import type { LocatedTransaction } from "@/lib/types/api";

export interface Place {
  key: string;
  name: string;
  locality: string | null;
  latitude: number;
  longitude: number;
  transactions: LocatedTransaction[];
}

function placeName(transaction: LocatedTransaction): string {
  return transaction.merchantName ?? transaction.name;
}

function locality(transaction: LocatedTransaction): string | null {
  const parts = [transaction.city, transaction.region].filter((part) => part !== null);

  return parts.length === 0 ? transaction.address : parts.join(", ");
}

export function groupIntoPlaces(transactions: LocatedTransaction[]): Place[] {
  const places = new Map<string, Place>();

  for (const transaction of transactions) {
    const key = [
      placeName(transaction),
      transaction.latitude.toFixed(4),
      transaction.longitude.toFixed(4),
    ].join("|");
    const place = places.get(key);

    if (place === undefined) {
      places.set(key, {
        key,
        name: placeName(transaction),
        locality: locality(transaction),
        latitude: transaction.latitude,
        longitude: transaction.longitude,
        transactions: [transaction],
      });
    } else {
      place.transactions.push(transaction);
    }
  }

  return [...places.values()];
}

export function placeSummary(place: Place): string {
  const count =
    place.transactions.length === 1 ? "1 transaction" : `${place.transactions.length} transactions`;

  return place.locality === null ? count : `${place.locality} · ${count}`;
}
