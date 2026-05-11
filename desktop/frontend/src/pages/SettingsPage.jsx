import { useState, useEffect, useCallback } from 'react';
import { Box, Typography, Switch, Chip, IconButton, Tooltip, Button, Select, MenuItem } from '@mui/material';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import LaunchIcon from '@mui/icons-material/Launch';
import RefreshIcon from '@mui/icons-material/Refresh';
import DownloadIcon from '@mui/icons-material/Download';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import { GlassCard, PageHeader } from '../components/common';
import { greenSwitchStyle, selectMenuProps } from '../constants';
import { useTheme } from '../context';
import { GetVersion } from '../../wailsjs/go/main/wailsConfig';
import { GetGitHubRepoSummary } from '../../wailsjs/go/main/App';
import { IsUpdateAvailable, GetLatestVersion, GetDownloadURL, CheckForUpdate } from '../../wailsjs/go/main/UpdateDetails';
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime';

function SettingsPage({
  audioDevice,
  setAudioDevice,
  isLinux,
  isFedora,
  startWithSystem,
  setStartWithSystem,
  startPlayingOnLaunch,
  setStartPlayingOnLaunch,
  startHidden,
  setStartHidden,
  systemTrayEnabled,
  setSystemTrayEnabled,
  notifyOnMinimize,
  setNotifyOnMinimize,
  notifyOnUpdate,
  setNotifyOnUpdate,
  customTitleBarEnabled,
  onCustomTitleBarChange,
  hideStatusBoxDefaultProfile,
  onHideStatusBoxDefaultProfileChange,
}) {
  const { activeThemeId, themes, setTheme, createCustomTheme, deleteCustomTheme } = useTheme();
  const [version, setVersion] = useState('Loading...');
  const [updateAvailable, setUpdateAvailable] = useState(false);
  const [latestVersion, setLatestVersion] = useState('Loading...');
  const [downloadURL, setDownloadURL] = useState('Loading...');
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [ghRepoMeta, setGhRepoMeta] = useState(null);
  const [customThemeName, setCustomThemeName] = useState('My Theme');
  const [customThemeMode, setCustomThemeMode] = useState('dark');
  const [customBgStart, setCustomBgStart] = useState('#071126');
  const [customBgMid, setCustomBgMid] = useState('#0f1f3d');
  const [customBgEnd, setCustomBgEnd] = useState('#152b52');
  const [customAccent, setCustomAccent] = useState('#4f9fff');
  const selectedTheme = themes.find((entry) => entry.id === activeThemeId);
  const customThemes = themes.filter((entry) => entry.kind === 'custom');

  const refreshUpdateInfo = useCallback(async () => {
    setIsRefreshing(true);
    try {
      await CheckForUpdate();
      const [available, latest, url] = await Promise.all([
        IsUpdateAvailable().catch(() => false),
        GetLatestVersion().catch(() => 'Unknown'),
        GetDownloadURL().catch(() => 'Unknown'),
      ]);
      setUpdateAvailable(available);
      setLatestVersion(latest);
      setDownloadURL(url);
    } catch (error) {
      console.error('Failed to check for updates:', error);
    } finally {
      setIsRefreshing(false);
    }
  }, []);

  useEffect(() => {
    GetVersion().then(setVersion).catch(() => setVersion('Unknown'));
    refreshUpdateInfo();
    GetGitHubRepoSummary()
      .then(setGhRepoMeta)
      .catch(() => setGhRepoMeta(null));
  }, [refreshUpdateInfo]);

  const handleCreateCustomTheme = () => {
    createCustomTheme({
      name: customThemeName,
      mode: customThemeMode,
      bgStart: customBgStart,
      bgMid: customBgMid,
      bgEnd: customBgEnd,
      accent: customAccent,
    });
  };

  return (
    <Box>
      <PageHeader title="Settings" />

      {/* Appearance Section */}
      <GlassCard sx={{ marginBottom: '24px' }}>
        <Typography
          variant="h6"
          sx={{
            color: 'var(--text-primary)',
            fontSize: '18px',
            fontWeight: 600,
            marginBottom: '24px',
          }}
        >
          Appearance
        </Typography>

        {/* Theme Selection */}
        <Box sx={{ marginBottom: '28px' }}>
          <Typography
            sx={{
              color: 'var(--text-primary)',
              fontSize: '15px',
              fontWeight: 500,
              marginBottom: '6px',
            }}
          >
            Application Theme
          </Typography>
          <Typography
            sx={{
              color: 'var(--text-tertiary)',
              fontSize: '13px',
              marginBottom: '12px',
            }}
          >
            Choose a preset theme or create your own custom theme
          </Typography>

          <Select
            fullWidth
            value={activeThemeId}
            onChange={(event) => setTheme(event.target.value)}
            renderValue={() => (
              <Box sx={{ display: 'flex', alignItems: 'center', gap: '10px', pr: '12px' }}>
                <Box sx={{ display: 'flex', gap: '6px', alignItems: 'center' }}>
                  <Box sx={{ width: 18, height: 18, borderRadius: '6px', border: '1px solid var(--input-border)', backgroundColor: selectedTheme?.colors.bgStart }} />
                  <Box sx={{ width: 18, height: 18, borderRadius: '6px', border: '1px solid var(--input-border)', backgroundColor: selectedTheme?.colors.bgMid }} />
                  <Box sx={{ width: 18, height: 18, borderRadius: '6px', border: '1px solid var(--input-border)', backgroundColor: selectedTheme?.colors.accent }} />
                </Box>
                <Box sx={{ minWidth: 0 }}>
                  <Typography sx={{ color: 'var(--text-primary)', fontSize: '14px', fontWeight: 600, lineHeight: 1.2 }}>
                    {selectedTheme?.name}
                  </Typography>
                  <Typography sx={{ color: 'var(--text-tertiary)', fontSize: '11px', lineHeight: 1.2, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {selectedTheme?.description}
                  </Typography>
                </Box>
              </Box>
            )}
            MenuProps={{
              PaperProps: {
                sx: {
                  mt: '8px',
                  borderRadius: '12px',
                  backgroundColor: 'var(--dropdown-bg)',
                  border: '1px solid var(--dropdown-border)',
                  maxHeight: '320px',
                  '& .MuiMenuItem-root': {
                    paddingY: '10px',
                    alignItems: 'flex-start',
                  },
                },
              },
            }}
            sx={{
              marginBottom: '12px',
              color: 'var(--text-primary)',
              backgroundColor: 'var(--input-bg)',
              borderRadius: '12px',
              '& .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--input-border)' },
              '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--input-border-hover)' },
              '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--accent-primary)' },
              '& .MuiSelect-icon': { color: 'var(--text-secondary)' },
            }}
          >
            {themes.map((entry) => (
              <MenuItem key={entry.id} value={entry.id}>
                <Box sx={{ display: 'flex', width: '100%', alignItems: 'flex-start', justifyContent: 'space-between', gap: '8px' }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: '10px', minWidth: 0 }}>
                    <Box sx={{ display: 'flex', gap: '6px', alignItems: 'center', mt: '2px' }}>
                      <Box sx={{ width: 16, height: 16, borderRadius: '5px', border: '1px solid var(--input-border)', backgroundColor: entry.colors.bgStart }} />
                      <Box sx={{ width: 16, height: 16, borderRadius: '5px', border: '1px solid var(--input-border)', backgroundColor: entry.colors.bgMid }} />
                      <Box sx={{ width: 16, height: 16, borderRadius: '5px', border: '1px solid var(--input-border)', backgroundColor: entry.colors.accent }} />
                    </Box>
                    <Box sx={{ minWidth: 0 }}>
                      <Typography sx={{ color: 'var(--text-primary)', fontSize: '13px', fontWeight: 600, lineHeight: 1.2 }}>
                        {entry.name}
                      </Typography>
                      <Typography sx={{ color: 'var(--text-tertiary)', fontSize: '11px', lineHeight: 1.2, marginTop: '2px' }}>
                        {entry.description}
                      </Typography>
                    </Box>
                  </Box>
                  {entry.kind === 'custom' && (
                    <IconButton
                      size="small"
                      onClick={(event) => {
                        event.preventDefault();
                        event.stopPropagation();
                        deleteCustomTheme(entry.id);
                      }}
                      sx={{
                        color: 'var(--text-tertiary)',
                        mt: '-2px',
                        '&:hover': { color: 'var(--danger)', backgroundColor: 'var(--danger-bg)' },
                      }}
                    >
                      <DeleteOutlineIcon sx={{ fontSize: '16px' }} />
                    </IconButton>
                  )}
                </Box>
              </MenuItem>
            ))}
          </Select>
          <Typography sx={{ color: 'var(--text-tertiary)', fontSize: '12px', marginBottom: '16px' }}>
            Theme list is scrollable, similar to Windows Terminal profiles.
          </Typography>

          {customThemes.length > 0 && (
            <Box sx={{ marginBottom: '16px' }}>
              <Typography sx={{ color: 'var(--text-primary)', fontSize: '13px', fontWeight: 600, marginBottom: '8px' }}>
                Custom Themes
              </Typography>
              <Box sx={{ display: 'flex', gap: '8px', overflowX: 'auto', paddingBottom: '4px' }}>
                {customThemes.map((entry) => (
                  <Box
                    key={entry.id}
                    sx={{
                      flexShrink: 0,
                      display: 'flex',
                      alignItems: 'center',
                      gap: '8px',
                      borderRadius: '999px',
                      border: '1px solid var(--input-border)',
                      backgroundColor: activeThemeId === entry.id ? 'var(--accent-bg)' : 'var(--input-bg)',
                      padding: '6px 10px',
                    }}
                  >
                    <Box sx={{ display: 'flex', gap: '4px' }}>
                      <Box sx={{ width: 10, height: 10, borderRadius: '3px', backgroundColor: entry.colors.bgStart }} />
                      <Box sx={{ width: 10, height: 10, borderRadius: '3px', backgroundColor: entry.colors.accent }} />
                    </Box>
                    <Typography sx={{ color: 'var(--text-secondary)', fontSize: '12px' }}>
                      {entry.name}
                    </Typography>
                    <IconButton
                      size="small"
                      onClick={() => deleteCustomTheme(entry.id)}
                      sx={{ color: 'var(--text-tertiary)', p: '2px', '&:hover': { color: 'var(--danger)' } }}
                    >
                      <DeleteOutlineIcon sx={{ fontSize: '14px' }} />
                    </IconButton>
                  </Box>
                ))}
              </Box>
            </Box>
          )}

          <Box sx={{ borderTop: '1px solid var(--card-border)', paddingTop: '14px' }}>
            <Typography sx={{ color: 'var(--text-primary)', fontSize: '14px', fontWeight: 600, marginBottom: '8px' }}>
              Create Custom Theme
            </Typography>
            <Box sx={{ display: 'grid', gridTemplateColumns: '1fr 130px', gap: '10px', marginBottom: '10px' }}>
              <Box
                component="input"
                type="text"
                value={customThemeName}
                onChange={(e) => setCustomThemeName(e.target.value)}
                placeholder="Theme name"
                sx={{
                  border: '1px solid var(--input-border)',
                  borderRadius: '10px',
                  backgroundColor: 'var(--input-bg)',
                  color: 'var(--text-primary)',
                  padding: '10px 12px',
                  fontSize: '13px',
                  outline: 'none',
                  '&:focus': { borderColor: 'var(--accent-primary)' },
                }}
              />
              <Select
                value={customThemeMode}
                onChange={(e) => setCustomThemeMode(e.target.value)}
                fullWidth
                MenuProps={selectMenuProps}
                sx={{
                  border: '1px solid var(--input-border)',
                  borderRadius: '10px',
                  backgroundColor: 'var(--input-bg)',
                  color: 'var(--text-primary)',
                  '& .MuiOutlinedInput-notchedOutline': { border: 'none' },
                  '& .MuiSelect-select': { padding: '10px 12px', fontSize: '13px' },
                  '& .MuiSelect-icon': { color: 'var(--text-secondary)' },
                }}
              >
                <MenuItem value="dark">Dark</MenuItem>
                <MenuItem value="light">Light</MenuItem>
              </Select>
            </Box>
            <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(90px, 1fr))', gap: '10px', marginBottom: '12px' }}>
              {[
                { label: 'BG 1', value: customBgStart, setValue: setCustomBgStart },
                { label: 'BG 2', value: customBgMid, setValue: setCustomBgMid },
                { label: 'BG 3', value: customBgEnd, setValue: setCustomBgEnd },
                { label: 'Accent', value: customAccent, setValue: setCustomAccent },
              ].map((entry) => (
                <Box key={entry.label} sx={{ display: 'flex', flexDirection: 'column', gap: '6px' }}>
                  <Typography sx={{ color: 'var(--text-tertiary)', fontSize: '11px' }}>
                    {entry.label}
                  </Typography>
                  <Box
                    component="input"
                    type="color"
                    value={entry.value}
                    onChange={(e) => entry.setValue(e.target.value)}
                    sx={{
                      width: '100%',
                      height: '34px',
                      border: '1px solid var(--input-border)',
                      borderRadius: '8px',
                      backgroundColor: 'transparent',
                      padding: '2px',
                      cursor: 'pointer',
                    }}
                  />
                </Box>
              ))}
            </Box>
            <Button
              variant="contained"
              onClick={handleCreateCustomTheme}
              sx={{
                background: 'linear-gradient(135deg, var(--accent-primary) 0%, var(--accent-secondary) 100%)',
                color: '#fff',
                textTransform: 'none',
                borderRadius: '10px',
                fontWeight: 600,
                '&:hover': {
                  background: 'linear-gradient(135deg, var(--accent-light) 0%, var(--accent-primary) 100%)',
                },
              }}
            >
              Save and Apply Theme
            </Button>
          </Box>
        </Box>

        {/* Custom Title Bar */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '4px' }}>
              <Typography
                sx={{
                  color: 'var(--text-primary)',
                  fontSize: '15px',
                  fontWeight: 500,
                }}
              >
                Use Custom Title Bar
              </Typography>
              <Chip
                label="Restart required"
                size="small"
                sx={{
                  fontSize: '11px',
                  fontWeight: 500,
                  height: '20px',
                  backgroundColor: 'var(--input-bg)',
                  color: 'var(--text-secondary)',
                  border: '1px solid var(--input-border)',
                  '& .MuiChip-label': {
                    px: '8px',
                    marginTop: '2px',
                  },
                }}
              />
            </Box>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Use the application's custom title bar. When disabled, the system title bar is used.
            </Typography>
          </Box>
          <Switch
            checked={customTitleBarEnabled}
            onChange={(e) => onCustomTitleBarChange(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>

        {/* Hide Default Profile in Status Box */}
        {!isLinux && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '20px' }}>
            <Box sx={{ flexGrow: 1, marginRight: '8px' }}>
              <Typography
                sx={{
                  color: 'var(--text-primary)',
                  fontSize: '15px',
                  fontWeight: 500,
                  marginBottom: '4px',
                }}
              >
                Hide Default Profile in Status Box
              </Typography>
              <Typography
                sx={{
                  color: 'var(--text-tertiary)',
                  fontSize: '13px',
                }}
              >
                Hide the default keyboard and mouse profile selector in the sidebar. This is useful if you rely entirely on application rules to determine the profile.
              </Typography>
            </Box>
            <Switch
              checked={hideStatusBoxDefaultProfile}
              onChange={(e) => onHideStatusBoxDefaultProfileChange(e.target.checked)}
              sx={greenSwitchStyle}
            />
          </Box>
        )}
      </GlassCard>

      {/* Application Settings Section */}
      <GlassCard sx={{ marginBottom: '24px' }}>
        <Typography
          variant="h6"
          sx={{
            color: 'var(--text-primary)',
            fontSize: '18px',
            fontWeight: 600,
            marginBottom: '24px',
          }}
        >
          Application Settings
        </Typography>

        {/* Start with System */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Typography
              sx={{
                color: 'var(--text-primary)',
                fontSize: '15px',
                fontWeight: 500,
                marginBottom: '4px',
              }}
            >
              Auto Launch
            </Typography>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Automatically launch the application when your system starts
            </Typography>
          </Box>
          <Switch
            checked={startWithSystem}
            onChange={(e) => setStartWithSystem(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>

        {/* Start Playing on Launch */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Typography
              sx={{
                color: 'var(--text-primary)',
                fontSize: '15px',
                fontWeight: 500,
                marginBottom: '4px',
              }}
            >
              Auto Start
            </Typography>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Begin playing keyboard and mouse sounds immediately when the application starts
            </Typography>
          </Box>
          <Switch
            checked={startPlayingOnLaunch}
            onChange={(e) => setStartPlayingOnLaunch(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>

        {/* Hide On Launch */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: !isFedora ? '20px' : '0px' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Typography
              sx={{
                color: 'var(--text-primary)',
                fontSize: '15px',
                fontWeight: 500,
                marginBottom: '4px',
              }}
            >
              Hide Window
            </Typography>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Automatically hide the application window when launched
            </Typography>
          </Box>
          <Switch
            checked={startHidden}
            onChange={(e) => setStartHidden(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>

        {/* System Tray */}
        {!isFedora && (
          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <Box sx={{ flexGrow: 1 }}>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '4px' }}>
                <Typography
                  sx={{
                    color: 'var(--text-primary)',
                    fontSize: '15px',
                    fontWeight: 500,
                  }}
                >
                  System Tray Icon
                </Typography>
                <Chip
                  label="Restart required"
                  size="small"
                  sx={{
                    fontSize: '11px',
                    fontWeight: 500,
                    height: '20px',
                    backgroundColor: 'var(--input-bg)',
                    color: 'var(--text-secondary)',
                    border: '1px solid var(--input-border)',
                    '& .MuiChip-label': {
                      px: '8px',
                      marginTop: '2px',
                    },
                  }}
                />
              </Box>
              <Typography
                sx={{
                  color: 'var(--text-tertiary)',
                  fontSize: '13px',
                }}
              >
                When enabled, closing the window minimizes the application to the system tray.
              </Typography>
            </Box>
            <Switch
              checked={systemTrayEnabled}
              onChange={(e) => setSystemTrayEnabled(e.target.checked)}
              sx={greenSwitchStyle}
            />
          </Box>
        )}
      </GlassCard>

      {/* Notification Settings Section */}
      <GlassCard sx={{ marginBottom: '24px' }}>
        <Typography
          variant="h6"
          sx={{
            color: 'var(--text-primary)',
            fontSize: '18px',
            fontWeight: 600,
            marginBottom: '24px',
          }}
        >
          Notification Settings
        </Typography>

        {/* Notify on Minimize */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Typography
              sx={{
                color: 'var(--text-primary)',
                fontSize: '15px',
                fontWeight: 500,
                marginBottom: '4px',
              }}
            >
              Application Hidden
            </Typography>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Notify me when the application is minimized to the system tray
            </Typography>
          </Box>
          <Switch
            checked={notifyOnMinimize}
            onChange={(e) => setNotifyOnMinimize(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>

        {/* Notify on Update */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Box sx={{ flexGrow: 1 }}>
            <Typography
              sx={{
                color: 'var(--text-primary)',
                fontSize: '15px',
                fontWeight: 500,
                marginBottom: '4px',
              }}
            >
              Update Available
            </Typography>
            <Typography
              sx={{
                color: 'var(--text-tertiary)',
                fontSize: '13px',
              }}
            >
              Notify me when an update is available
            </Typography>
          </Box>
          <Switch
            checked={notifyOnUpdate}
            onChange={(e) => setNotifyOnUpdate(e.target.checked)}
            sx={greenSwitchStyle}
          />
        </Box>
      </GlassCard>

      {/* Application Details Section */}
      <GlassCard>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '24px' }}>
          <Typography
            variant="h6"
            sx={{
              color: 'var(--text-primary)',
              fontSize: '18px',
              fontWeight: 600,
            }}
          >
            Application Details
          </Typography>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            {updateAvailable ? (
              <Chip
                icon={<DownloadIcon sx={{ fontSize: '16px !important' }} />}
                label={`Update Available (${latestVersion})`}
                onClick={() => BrowserOpenURL(downloadURL)}
                sx={{
                  backgroundColor: 'var(--accent-bg)',
                  color: 'var(--accent-primary)',
                  border: '1px solid var(--accent-border)',
                  fontSize: '12px',
                  fontWeight: 500,
                  height: '28px',
                  cursor: 'pointer',
                  '& .MuiChip-icon': {
                    color: 'var(--accent-primary)',
                    marginLeft: '8px',
                    marginRight: '-8px'
                  },
                  '&:hover': {
                    backgroundColor: 'var(--accent-bg-hover)',
                    borderColor: 'var(--accent-primary)',
                  },
                }}
              />
            ) : (
              <Chip
                icon={<CheckCircleIcon sx={{ fontSize: '16px !important' }} />}
                label="Up To Date"
                sx={{
                  backgroundColor: 'var(--accent-bg)',
                  color: 'var(--accent-primary)',
                  border: '1px solid var(--accent-border)',
                  fontSize: '12px',
                  fontWeight: 500,
                  height: '28px',
                  '& .MuiChip-icon': {
                    color: 'var(--accent-primary)',
                  },
                }}
              />
            )}
            <Tooltip title="Check for Update">
              <IconButton
                onClick={refreshUpdateInfo}
                disabled={isRefreshing}
                sx={{
                  mr: '-10px',
                  color: 'var(--text-secondary)',
                  '&:hover': {
                    color: 'var(--accent-primary)',
                    backgroundColor: 'var(--hover-bg)',
                  },
                  '&.Mui-disabled': {
                    color: 'var(--text-tertiary)',
                  },
                }}
              >
                <RefreshIcon 
                  sx={{ 
                    fontSize: '20px',
                    animation: isRefreshing ? 'spin 1s linear infinite' : 'none',
                    '@keyframes spin': {
                      '0%': { transform: 'rotate(0deg)' },
                      '100%': { transform: 'rotate(360deg)' },
                    },
                  }} 
                />
              </IconButton>
            </Tooltip>
          </Box>
        </Box>

        {/* Version */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <Typography
            sx={{
              color: 'var(--text-secondary)',
              fontSize: '14px',
              fontWeight: 500,
            }}
          >
            Version
          </Typography>
          <Typography
            sx={{
              color: 'var(--text-primary)',
              fontSize: '14px',
              fontWeight: 600,
              fontFamily: 'monospace',
            }}
          >
            {version}
          </Typography>
        </Box>

        {/* Website Link */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <Typography
            sx={{
              color: 'var(--text-secondary)',
              fontSize: '14px',
              fontWeight: 500,
            }}
          >
            Website
          </Typography>
          <Box
            onClick={() => BrowserOpenURL('https://keyboardsounds.pro/')}
            sx={{
              display: 'flex',
              alignItems: 'center',
              gap: '6px',
              color: 'var(--accent-primary)',
              fontSize: '14px',
              fontWeight: 500,
              textDecoration: 'none',
              cursor: 'pointer',
              '&:hover': {
                color: 'var(--accent-light)',
                textDecoration: 'underline',
              },
            }}
          >
            keyboardsounds.pro
            <LaunchIcon sx={{ fontSize: '14px' }} />
          </Box>
        </Box>

        {/* GitHub Link */}
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
          <Typography
            sx={{
              color: 'var(--text-secondary)',
              fontSize: '14px',
              fontWeight: 500,
            }}
          >
            GitHub
          </Typography>
          <Box sx={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', gap: '2px', maxWidth: '72%' }}>
            <Box
              onClick={() => BrowserOpenURL('https://github.com/RaSan147/keyboardsounds-prime')}
              sx={{
                display: 'flex',
                alignItems: 'center',
                gap: '6px',
                color: 'var(--accent-primary)',
                fontSize: '14px',
                fontWeight: 500,
                textDecoration: 'none',
                cursor: 'pointer',
                '&:hover': {
                  color: 'var(--accent-light)',
                  textDecoration: 'underline',
                },
              }}
            >
              RaSan147/keyboardsounds-prime
              <LaunchIcon sx={{ fontSize: '14px' }} />
            </Box>
            {ghRepoMeta != null && (
              <Typography
                component="span"
                sx={{
                  fontSize: '11px',
                  color: 'var(--text-tertiary)',
                  fontWeight: 400,
                  lineHeight: 1.25,
                  letterSpacing: '0.01em',
                }}
              >
                ★ {ghRepoMeta.stars.toLocaleString()} · forks {ghRepoMeta.forks.toLocaleString()}
              </Typography>
            )}
          </Box>
        </Box>
      </GlassCard>
    </Box>
  );
}

export default SettingsPage;
