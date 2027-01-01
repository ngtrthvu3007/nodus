import { MutationCache, QueryCache, QueryClient, type QueryKey } from "@tanstack/react-query";
import { CURRENT_USER_KEY, isEmailNotVerified, isUnauthenticated } from "@/features/auth";

const isAccessLost = (error: unknown) => isUnauthenticated(error) || isEmailNotVerified(error);

const isCurrentUserQuery = (queryKey: QueryKey) => queryKey[0] === CURRENT_USER_KEY[0];

const shouldRetry = (failureCount: number, error: unknown) => !isAccessLost(error) && failureCount < 1;

export const createQueryClient = (): QueryClient => {
  // SessionGate then shows the login page or the verify screen.
  const reloadCurrentUser = () => {
    queryClient.invalidateQueries({ queryKey: CURRENT_USER_KEY });
  };

  const handleQueryError = (error: unknown, queryKey: QueryKey) => {
    // Otherwise its own failure would reload it forever.
    if (isCurrentUserQuery(queryKey)) return;

    if (isAccessLost(error)) reloadCurrentUser();
  };

  const handleMutationError = (error: unknown) => {
    if (isAccessLost(error)) reloadCurrentUser();
  };

  const queryClient: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: (error, query) => handleQueryError(error, query.queryKey) }),
    mutationCache: new MutationCache({ onError: handleMutationError }),
    defaultOptions: { queries: { staleTime: 30_000, retry: shouldRetry, refetchOnWindowFocus: false } },
  });

  return queryClient;
};
