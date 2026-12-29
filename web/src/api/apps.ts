// The apps that F12 knows. Those that people described are in the draft.
import { useQuery } from "@tanstack/react-query";
import type { App } from "./model";
import { get } from "./queries";

export const useBuiltInApps = () => useQuery({ ...get<App[]>("apps"), staleTime: Number.POSITIVE_INFINITY });
