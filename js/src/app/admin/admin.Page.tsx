import { Navigate } from "react-router";

import { AddUserDialog } from "@/app/admin/_components/add-user-dialog";
import {
  AllowedUserList,
  AllowedUserListSkeleton,
} from "@/app/admin/_components/allowed-user-list";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { useAllowedUsers } from "@/lib/queries/admin-users";
import { useMe } from "@/lib/queries/me";

function AllowedUserResults({ currentUserId }: { currentUserId: string }) {
  const users = useAllowedUsers();

  if (users.isPending) {
    return <AllowedUserListSkeleton />;
  }

  if (users.isError) {
    return <ErrorState error={users.error} onRetry={users.refetch} />;
  }

  if (users.data.length === 0) {
    return (
      <EmptyState title="No users" description="Use Add user to let someone sign in to fin." />
    );
  }

  return (
    <AllowedUserList
      users={users.data}
      currentUserId={currentUserId}
      hasMore={users.hasNextPage}
      loadingMore={users.isFetchingNextPage}
      onLoadMore={users.fetchNextPage}
    />
  );
}

export function AdminPage() {
  const me = useMe();

  if (!me.isSuccess || !me.data.isAdmin) {
    return <Navigate to="/" replace />;
  }

  return (
    <DetailPanel title="Admin" backLabel="Home" backTo="/" actions={<AddUserDialog />}>
      <AllowedUserResults currentUserId={me.data.id} />
    </DetailPanel>
  );
}
