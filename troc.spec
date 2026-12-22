Name:           troc
Version: 0.6.1
Release:        1%{?dist}
Summary:        Simple cron (or any script) monitoring

License:        MIT
URL:            https://github.com/samcarswell/troc
Source0:        %{name}-%{version}.tar.gz

BuildRequires: golang
BuildRequires: git
Requires: glibc

%description
troc is a wrapper for shell commands that provides the following:
- Automatically stores stdout/stderr logs of jobs.
- Watch and tail stdout/stderr of running or past jobs.
- Keeps a history of all job runs in a local sqlite database.
- Query job runs using the troc cli.
- Ensures that only one instance of a job is ran at a time; keeps a log of skipped runs.
- Notifications. ntfy and slack support is built-in, but custom systems can be configured.
- Single executable; no daemon.


%prep
%autosetup

%build
export TROC_BUILD_VERSION=%{version}
./build .

%install
install -Dm0755 %{name} %{buildroot}%{_bindir}/%{name}

%files
%{_bindir}/%{name}
%doc README.md
%doc CHANGELOG.md

%changelog
* Tue Dec 22 2026 Samuel Carswell <samuelrcarswell@gmail.com> 0.6.1-1
- 
- ### Added
- `duration_seconds` output for a run displaying the total numbers of seconds, including `Running` runs.

* Fri Dec 11 2026 Samuel Carswell <samuelrcarswell@gmail.com> 0.6.0-1
- 
- ### Added
- 
- Notifications can now be sent by `ntfy`.
- Notifications can now be sent by custom scripts.
- `job add` prints job info to stdout.
- 
- ### Changed
- 
- Notifications default to using `ntfy`. Set `notify.system` to `slack` to use Slack.
- 
- ### Removed
- 
- Config value `lockdir`. Database querying for running jobs has replaced lock files.
- 
- ### Fixed
- 
- Runs that fail to notify correctly print run information to stdout.
- 
