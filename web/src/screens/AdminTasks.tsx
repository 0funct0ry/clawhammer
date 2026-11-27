import { Box } from "../components/Box";
import { AdminTasksTable, useAdminTasks } from "./AdminTasksPanel";

/** Admin › Tasks and queues: the recent background tasks and their status (maintenance operations; Pipeline queues arrive with Runners). */
export function AdminTasks() {
  const { tasks, err } = useAdminTasks();
  return <Box title="Tasks and queues" right={tasks?.length}><AdminTasksTable tasks={tasks} err={err} /></Box>;
}
