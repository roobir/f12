// Keeps the menu and everything around a page when the page itself fails, instead of leaving the window empty.
import { Component, type ReactNode } from "react";
import { Button } from "./ui/button";

export class Crash extends Component<{ children: ReactNode }, { error?: Error }> {
  override state: { error?: Error } = {};

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  override render() {
    const { error } = this.state;
    if (!error) return this.props.children;
    return (
      <div role="alert" className="grid justify-items-start gap-3 rounded-md border border-stop px-4 py-3">
        <p className="font-medium text-stop">This page has a fault and cannot be shown.</p>
        <p>Your sites are not affected. Please report it on GitHub with this message:</p>
        <code className="break-all">{error.message}</code>
        <Button onClick={() => this.setState({ error: undefined })}>Try again</Button>
      </div>
    );
  }
}
