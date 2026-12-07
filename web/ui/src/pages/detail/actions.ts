import { ActionFunction, redirect } from "react-router";
import { toast } from "@/hooks/use-toast";
import * as api from "@/lib/api/api";


const deleteAction: ActionFunction = async ({ params, request }) => {
  const id = params?.id;

  if (!id) throw new Error("id was not set");

  try {
    await api.post('delete', { id: parseInt(id) });
  } catch (err) {
    toast({
      title: "Error",
      description: `Could not delete result: ${err}`,
      variant: "destructive"
    });

    return null;
  }

  toast({
    description: "Result deleted"
  });

  // Return to the gallery page the user was on, with its filters intact. The
  // gallery passes its query string along when it links to a screenshot; fall
  // back to the unfiltered gallery for direct visits.
  const url = new URL(request.url);
  const from = url.searchParams.get("from");
  if (from && from.startsWith("/gallery")) {
    return redirect(from);
  }

  return redirect("/gallery");
};

export { deleteAction };
