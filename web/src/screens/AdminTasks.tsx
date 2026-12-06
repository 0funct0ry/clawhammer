import { Box } from "../components/Box";
import { AdminTasksTable, useAdminTasks } from "./AdminTasksPanel";

/** Admin › Tasks and queues: the recent background tasks and their status (maintenance operations). Failed or cancelled tasks can be retried, queued or running ones cancelled. */
export function AdminTasks() {
  const { tasks, err, cancel, retry } = useAdminTasks();
  return <Box title="Tasks and queues" right={tasks?.length}><AdminTasksTable tasks={tasks} err={err} onCancel={cancel} onRetry={retry} /></Box>;
}
