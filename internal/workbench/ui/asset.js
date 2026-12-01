export function bindAsset(target, read, set, process, report) {
  target.querySelector('button').addEventListener('click', () => {
    try {
      // Restarting wipes the replay, so any drill point or adoption that
      // referred to those balls is dropped too.
      const { practice, ...rest } = read();
      const request = {
        ...rest,
        actions: []
      };
      void practice;
      set(request);
      process(request);
    } catch (error) {
      report(error);
    }
  });
}
