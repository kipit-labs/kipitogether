import { useQuery } from "@tanstack/react-query";
import { useMe as useAccount } from "@kipit-labs/accounts";

import { api, type User } from "./api";
import { kept } from "./kept";

/** The sign-in state with kipitogether's own fields; the accounts package reads the same query. */
export const authQuery = { queryKey: ["auth"], queryFn: () => kept("auth", api.authState, (state) => !!state.user), staleTime: Infinity } as const;

/** Pages only for the signed out: App shows them instead of the router's. */
export const signedOutPaths = ["/login", "/register", "/forgot-password", "/link-account"];

/** The signed-in user: only the signed-in app calls it. */
export const useMe = () => useAccount<User>();

/** Whether people can be friends, and plan together: connected to kipitid. */
export const useFriendsOn = () => !!useQuery(authQuery).data?.account;
